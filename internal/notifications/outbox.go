// Package notifications owns the transactional outbox and its worker.
package notifications

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"appointmenthub.local/app/internal/database"
)

// Message is enqueued in the same transaction as the domain change.
type Message struct {
	OrganizationID int64
	DedupeKey      string
	Kind           string
	Recipient      string
	BookingID      *int64
	BookingVersion *int
	Payload        map[string]any
}

// Enqueue writes the message if its dedupe key is new.
func Enqueue(ctx context.Context, q database.Querier, m Message) error {
	payload, err := json.Marshal(m.Payload)
	if err != nil {
		return err
	}
	_, err = q.Exec(ctx, `
		INSERT INTO outbox_message(organization_id, dedupe_key, kind, booking_id, booking_version, recipient, payload)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
		ON CONFLICT (dedupe_key) DO NOTHING`,
		m.OrganizationID, m.DedupeKey, m.Kind, m.BookingID, m.BookingVersion, m.Recipient, payload)
	if err != nil {
		return fmt.Errorf("enqueue notification: %w", err)
	}
	return nil
}

// Mail is the rendered message handed to a sender.
type Mail struct {
	To      string
	Subject string
	Body    string
}

// Sender delivers mail. M2 uses a fake/local adapter; no real SMTP.
type Sender interface {
	Send(ctx context.Context, m Mail) error
}

var errIdle = errors.New("outbox idle")

// Worker processes the outbox in two phases: a short claim transaction and a
// short finalize transaction, with delivery outside any transaction.
type Worker struct {
	DB             *database.DB
	OrganizationID int64
	Sender         Sender
}

// ProcessOnce claims and delivers at most one message.
func (w *Worker) ProcessOnce(ctx context.Context, workerID string) (string, error) {
	var (
		id        int64
		booking   *int64
		version   *int
		recipient *string
		kind      string
		payload   []byte
		stale     bool
	)

	err := w.DB.InTx(ctx, database.TenantContext{OrganizationID: w.OrganizationID, Role: "system"}, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			SELECT id, booking_id, booking_version, recipient, kind, payload
			  FROM outbox_message
			 WHERE status = 'pending' AND next_attempt_at <= now()
			 ORDER BY id
			 FOR UPDATE SKIP LOCKED
			 LIMIT 1`).Scan(&id, &booking, &version, &recipient, &kind, &payload)
		if errors.Is(err, pgx.ErrNoRows) {
			return errIdle
		}
		if err != nil {
			return err
		}

		if booking != nil && version != nil {
			var current int
			if err := tx.QueryRow(ctx, `SELECT version FROM booking WHERE id = $1`, *booking).Scan(&current); err == nil && current != *version {
				if _, err := tx.Exec(ctx, `UPDATE outbox_message SET status='superseded' WHERE id=$1`, id); err != nil {
					return err
				}
				stale = true
				return nil
			}
		}

		_, err = tx.Exec(ctx, `
			UPDATE outbox_message
			   SET status='leased', lease_owner=$2, lease_expires_at=now() + interval '1 minute'
			 WHERE id=$1`, id, workerID)
		return err
	})
	if errors.Is(err, errIdle) {
		return "idle", nil
	}
	if err != nil {
		return "", err
	}
	if stale {
		return "superseded", nil
	}

	to := ""
	if recipient != nil {
		to = *recipient
	}
	var sendErr error
	if w.Sender != nil {
		sendErr = w.Sender.Send(ctx, Mail{To: to, Subject: "AppointmentHub: " + kind, Body: string(payload)})
	}

	final := ""
	err = w.DB.InTx(ctx, database.TenantContext{OrganizationID: w.OrganizationID, Role: "system"}, func(tx pgx.Tx) error {
		if sendErr != nil {
			_, err := tx.Exec(ctx, `
				UPDATE outbox_message
				   SET status = CASE WHEN attempts + 1 >= 5 THEN 'dead' ELSE 'pending' END,
				       attempts = attempts + 1,
				       next_attempt_at = now() + (interval '1 second' * power(2, attempts + 1)),
				       last_error = $3,
				       lease_owner = NULL, lease_expires_at = NULL
				 WHERE id = $1 AND status = 'leased' AND lease_owner = $2`,
				id, workerID, "delivery_failed")
			final = "retry"
			return err
		}
		tag, err := tx.Exec(ctx, `
			UPDATE outbox_message SET status='sent', sent_at=now(), attempts=attempts+1
			 WHERE id=$1 AND status='leased' AND lease_owner=$2`, id, workerID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			final = "lease_lost"
			return nil
		}
		if _, err := tx.Exec(ctx, `INSERT INTO outbox_send_log(outbox_id) VALUES ($1) ON CONFLICT DO NOTHING`, id); err != nil {
			return err
		}
		final = "sent"
		return nil
	})
	if err != nil {
		return "", err
	}
	return final, nil
}

// RecoverExpiredLeases returns expired leases to pending for one organization.
func (w *Worker) RecoverExpiredLeases(ctx context.Context) (int64, error) {
	var n int64
	err := w.DB.InTx(ctx, database.TenantContext{OrganizationID: w.OrganizationID, Role: "system"}, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
			UPDATE outbox_message
			   SET status='pending', lease_owner=NULL, lease_expires_at=NULL
			 WHERE status='leased' AND lease_expires_at < now()`)
		if err != nil {
			return err
		}
		n = tag.RowsAffected()
		return nil
	})
	return n, err
}

// Heartbeat records that a worker is alive. It is a global operational row, not
// tenant data, and is intentionally not under RLS.
func Heartbeat(ctx context.Context, q database.Querier, name string) error {
	_, err := q.Exec(ctx, `
		INSERT INTO worker_heartbeat(name, last_seen_at) VALUES ($1, now())
		ON CONFLICT (name) DO UPDATE SET last_seen_at = now()`, name)
	return err
}

// FileSender is a local, synthetic delivery adapter. It appends one JSON line
// per message to a 0600 file. It never sends e-mail, SMS or any external
// notification, and it is not an SMTP client.
type FileSender struct {
	Path string
	mu   sync.Mutex
}

// Send appends the message to the configured file.
func (f *FileSender) Send(ctx context.Context, m Mail) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if f.Path == "" {
		return errors.New("file sender: path is required")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	file, err := os.OpenFile(f.Path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer file.Close()
	line := map[string]any{
		"time": time.Now().UTC().Format(time.RFC3339Nano),
		"to":   m.To, "subject": m.Subject, "body": m.Body,
	}
	return json.NewEncoder(file).Encode(line)
}
