package notifications

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"appointmenthub.local/app/internal/database"
	"appointmenthub.local/app/internal/migrate"
	"appointmenthub.local/app/migrations"
)

type memorySender struct {
	sent []Mail
	fail bool
}

func (m *memorySender) Send(_ context.Context, mail Mail) error {
	if m.fail {
		return errors.New("smtp down")
	}
	m.sent = append(m.sent, mail)
	return nil
}

func TestWorkerIntegration(t *testing.T) {
	appDSN := os.Getenv("TEST_DATABASE_URL")
	ownerDSN := os.Getenv("TEST_MIGRATION_URL")
	if appDSN == "" || ownerDSN == "" {
		t.Skip("TEST_DATABASE_URL and TEST_MIGRATION_URL are required (PostgreSQL); SQLite is not a substitute")
	}
	ctx := context.Background()

	owner, err := pgxpool.New(ctx, ownerDSN)
	if err != nil {
		t.Fatalf("owner pool: %v", err)
	}
	defer owner.Close()
	if _, err := migrate.New(owner, migrations.FS).Up(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if _, err := owner.Exec(ctx, `TRUNCATE outbox_message, outbox_send_log, organization RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("truncate: %v", err)
	}
	var orgID int64
	if err := owner.QueryRow(ctx, `INSERT INTO organization(name, slug) VALUES ('Notif Org','notif-org') RETURNING id`).Scan(&orgID); err != nil {
		t.Fatalf("org: %v", err)
	}
	if _, err := owner.Exec(ctx, `INSERT INTO outbox_message(organization_id, dedupe_key, kind, recipient, payload)
		VALUES ($1,'notif-1','booking.confirmed','cliente@example.test','{}')`, orgID); err != nil {
		t.Fatalf("outbox seed: %v", err)
	}

	app, err := pgxpool.New(ctx, appDSN)
	if err != nil {
		t.Fatalf("app pool: %v", err)
	}
	defer app.Close()

	sender := &memorySender{}
	worker := &Worker{DB: &database.DB{Pool: app}, OrganizationID: orgID, Sender: sender}
	outcome, err := worker.ProcessOnce(ctx, "test-worker")
	if err != nil {
		t.Fatalf("ProcessOnce: %v", err)
	}
	if outcome != "sent" {
		t.Fatalf("unexpected outcome %q", outcome)
	}
	if len(sender.sent) != 1 {
		t.Fatalf("expected one send, got %d", len(sender.sent))
	}
	var logged int
	if err := owner.QueryRow(ctx, `SELECT count(*) FROM outbox_send_log`).Scan(&logged); err != nil || logged != 1 {
		t.Fatalf("send log: %d err=%v", logged, err)
	}
}

func setupOutbox(t *testing.T) (context.Context, *pgxpool.Pool, *pgxpool.Pool, int64) {
	t.Helper()
	appDSN := os.Getenv("TEST_DATABASE_URL")
	ownerDSN := os.Getenv("TEST_MIGRATION_URL")
	if appDSN == "" || ownerDSN == "" {
		t.Skip("TEST_DATABASE_URL and TEST_MIGRATION_URL are required (PostgreSQL)")
	}
	ctx := context.Background()
	owner, err := pgxpool.New(ctx, ownerDSN)
	if err != nil {
		t.Fatalf("owner pool: %v", err)
	}
	t.Cleanup(owner.Close)
	if _, err := migrate.New(owner, migrations.FS).Up(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if _, err := owner.Exec(ctx, `TRUNCATE outbox_message, outbox_send_log, worker_heartbeat, organization RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("truncate: %v", err)
	}
	var orgID int64
	if err := owner.QueryRow(ctx, `INSERT INTO organization(name, slug) VALUES ('Worker Org','worker-org') RETURNING id`).Scan(&orgID); err != nil {
		t.Fatalf("org: %v", err)
	}
	app, err := pgxpool.New(ctx, appDSN)
	if err != nil {
		t.Fatalf("app pool: %v", err)
	}
	t.Cleanup(app.Close)
	return ctx, owner, app, orgID
}

func TestHeartbeatIntegration(t *testing.T) {
	ctx, owner, app, _ := setupOutbox(t)
	if _, err := owner.Exec(ctx, `INSERT INTO worker_heartbeat(name, last_seen_at) VALUES ('w1', now()-interval '1 hour')`); err != nil {
		t.Fatal(err)
	}
	before := time.Now().Add(-30 * time.Minute)
	if err := Heartbeat(ctx, app, "w1"); err != nil {
		t.Fatalf("heartbeat: %v", err)
	}
	var last time.Time
	if err := owner.QueryRow(ctx, `SELECT last_seen_at FROM worker_heartbeat WHERE name='w1'`).Scan(&last); err != nil {
		t.Fatal(err)
	}
	if last.Before(before) {
		t.Fatalf("heartbeat not refreshed: %v", last)
	}
	if err := Heartbeat(ctx, app, "w2"); err != nil {
		t.Fatalf("heartbeat insert: %v", err)
	}
	var n int
	if err := owner.QueryRow(ctx, `SELECT count(*) FROM worker_heartbeat`).Scan(&n); err != nil || n != 2 {
		t.Fatalf("heartbeat rows=%d err=%v", n, err)
	}
}

func TestWorkerRetryBackoffAndDead(t *testing.T) {
	ctx, owner, app, orgID := setupOutbox(t)
	if _, err := owner.Exec(ctx, `INSERT INTO outbox_message(organization_id, dedupe_key, kind, recipient, payload)
		VALUES ($1,'retry-1','booking.confirmed','x@example.test','{}')`, orgID); err != nil {
		t.Fatal(err)
	}
	failing := &memorySender{fail: true}
	w := &Worker{DB: &database.DB{Pool: app}, OrganizationID: orgID, Sender: failing}
	for attempt := 1; attempt <= 5; attempt++ {
		if _, err := owner.Exec(ctx, `UPDATE outbox_message SET next_attempt_at=now() WHERE dedupe_key='retry-1'`); err != nil {
			t.Fatal(err)
		}
		outcome, err := w.ProcessOnce(ctx, "w-retry")
		if err != nil {
			t.Fatalf("attempt %d: %v", attempt, err)
		}
		if outcome != "retry" {
			t.Fatalf("attempt %d: outcome %q", attempt, outcome)
		}
		var status string
		var tries int
		var next time.Time
		if err := owner.QueryRow(ctx, `SELECT status, attempts, next_attempt_at FROM outbox_message WHERE dedupe_key='retry-1'`).Scan(&status, &tries, &next); err != nil {
			t.Fatal(err)
		}
		if tries != attempt {
			t.Fatalf("attempts=%d want %d", tries, attempt)
		}
		wantStatus := "pending"
		if attempt >= 5 {
			wantStatus = "dead"
		}
		if status != wantStatus {
			t.Fatalf("attempt %d: status %q want %q", attempt, status, wantStatus)
		}
		if attempt < 5 && !next.After(time.Now()) {
			t.Fatalf("attempt %d: backoff not scheduled: %v", attempt, next)
		}
	}
}

func TestWorkerLeaseRecoveryAndGracefulClaim(t *testing.T) {
	ctx, owner, app, orgID := setupOutbox(t)
	if _, err := owner.Exec(ctx, `INSERT INTO outbox_message(organization_id, dedupe_key, kind, recipient, payload, status, lease_owner, lease_expires_at)
		VALUES ($1,'lease-1','booking.confirmed','x@example.test','{}','leased','crashed-worker', now()-interval '1 minute')`, orgID); err != nil {
		t.Fatal(err)
	}
	w := &Worker{DB: &database.DB{Pool: app}, OrganizationID: orgID, Sender: &memorySender{}}
	n, err := w.RecoverExpiredLeases(ctx)
	if err != nil || n != 1 {
		t.Fatalf("recover: n=%d err=%v", n, err)
	}
	outcome, err := w.ProcessOnce(ctx, "w-lease")
	if err != nil || outcome != "sent" {
		t.Fatalf("after recovery: outcome=%q err=%v", outcome, err)
	}
}

func TestWorkerSupersedesStaleVersion(t *testing.T) {
	ctx, owner, app, orgID := setupOutbox(t)
	var providerID, serviceID, customerID, bookingID int64
	if err := owner.QueryRow(ctx, `INSERT INTO professional(organization_id, display_name, timezone) VALUES ($1,'P','UTC') RETURNING id`, orgID).Scan(&providerID); err != nil {
		t.Fatal(err)
	}
	if err := owner.QueryRow(ctx, `INSERT INTO service(organization_id, name, duration_minutes) VALUES ($1,'S',30) RETURNING id`, orgID).Scan(&serviceID); err != nil {
		t.Fatal(err)
	}
	if err := owner.QueryRow(ctx, `INSERT INTO customer(organization_id, name, email) VALUES ($1,'C','c@example.test') RETURNING id`, orgID).Scan(&customerID); err != nil {
		t.Fatal(err)
	}
	if err := owner.QueryRow(ctx, `INSERT INTO booking(organization_id, provider_id, service_id, customer_id, start_at, end_at, occupied, version, provider_timezone_snapshot)
		VALUES ($1,$2,$3,$4,'2027-01-05T12:00Z','2027-01-05T12:30Z',tstzrange('2027-01-05T12:00Z','2027-01-05T12:30Z','[)'),2,'UTC') RETURNING id`,
		orgID, providerID, serviceID, customerID).Scan(&bookingID); err != nil {
		t.Fatal(err)
	}
	if _, err := owner.Exec(ctx, `INSERT INTO outbox_message(organization_id, dedupe_key, kind, booking_id, booking_version, payload)
		VALUES ($1,'stale-1','booking.confirmed',$2,1,'{}')`, orgID, bookingID); err != nil {
		t.Fatal(err)
	}
	sender := &memorySender{}
	w := &Worker{DB: &database.DB{Pool: app}, OrganizationID: orgID, Sender: sender}
	outcome, err := w.ProcessOnce(ctx, "w-stale")
	if err != nil || outcome != "superseded" {
		t.Fatalf("outcome=%q err=%v", outcome, err)
	}
	if len(sender.sent) != 0 {
		t.Fatalf("stale message was sent: %d", len(sender.sent))
	}
	var status string
	if err := owner.QueryRow(ctx, `SELECT status FROM outbox_message WHERE dedupe_key='stale-1'`).Scan(&status); err != nil || status != "superseded" {
		t.Fatalf("status=%q err=%v", status, err)
	}
}

func TestFileSender(t *testing.T) {
	path := filepath.Join(t.TempDir(), "outbox.jsonl")
	sender := &FileSender{Path: path}
	if err := sender.Send(context.Background(), Mail{To: "a@example.test", Subject: "s1", Body: `{"x":1}`}); err != nil {
		t.Fatal(err)
	}
	if err := sender.Send(context.Background(), Mail{To: "b@example.test", Subject: "s2", Body: "plain"}); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("permissions = %o, want 600", info.Mode().Perm())
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := 0
	for _, line := range bytes.Split(bytes.TrimSpace(raw), []byte("\n")) {
		if len(line) == 0 {
			continue
		}
		lines++
		var v map[string]any
		if err := json.Unmarshal(line, &v); err != nil {
			t.Fatalf("invalid JSON line: %v", err)
		}
		if v["to"] == nil || v["subject"] == nil {
			t.Fatalf("missing fields: %v", v)
		}
	}
	if lines != 2 {
		t.Fatalf("lines = %d, want 2", lines)
	}
	if err := (&FileSender{}).Send(context.Background(), Mail{}); err == nil {
		t.Fatal("empty path must fail")
	}
}

// TestEnqueueDeduplicates proves that enqueueing the same logical message
// repeatedly in one transaction writes exactly one row (the first wins).
func TestEnqueueDeduplicates(t *testing.T) {
	ctx, owner, app, orgID := setupOutbox(t)
	db := &database.DB{Pool: app}
	err := db.InTx(ctx, database.TenantContext{OrganizationID: orgID, Role: "system"}, func(tx pgx.Tx) error {
		for i := 0; i < 3; i++ {
			if err := Enqueue(ctx, tx, Message{
				OrganizationID: orgID, DedupeKey: "dup-1", Kind: "booking.confirmed",
				Payload: map[string]any{"attempt": i},
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	var n int
	var payload []byte
	if err := owner.QueryRow(ctx, `SELECT count(*) FROM outbox_message WHERE dedupe_key='dup-1'`).Scan(&n); err != nil {
		t.Fatalf("count: %v", err)
	}
	if n != 1 {
		t.Fatalf("rows = %d, want 1", n)
	}
	if err := owner.QueryRow(ctx, `SELECT payload FROM outbox_message WHERE dedupe_key='dup-1'`).Scan(&payload); err != nil {
		t.Fatalf("payload: %v", err)
	}
	if string(payload) != `{"attempt": 0}` {
		t.Fatalf("payload = %s, want the first attempt", payload)
	}
}

func TestWorkerConcurrentClaims(t *testing.T) {
	ctx, owner, app, orgID := setupOutbox(t)
	const messages = 10
	for i := 0; i < messages; i++ {
		if _, err := owner.Exec(ctx, `INSERT INTO outbox_message(organization_id, dedupe_key, kind, recipient, payload)
			VALUES ($1, $2, 'booking.confirmed', 'x@example.test', '{}')`, orgID, fmt.Sprintf("conc-%d", i)); err != nil {
			t.Fatal(err)
		}
	}
	const workers = 5
	senders := make([]*memorySender, workers)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		senders[w] = &memorySender{}
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			worker := &Worker{DB: &database.DB{Pool: app}, OrganizationID: orgID, Sender: senders[w]}
			id := fmt.Sprintf("worker-%d", w)
			for i := 0; i < messages; i++ {
				outcome, err := worker.ProcessOnce(ctx, id)
				if err != nil {
					t.Errorf("worker %d: %v", w, err)
					return
				}
				if outcome == "idle" {
					return
				}
			}
		}(w)
	}
	wg.Wait()
	sent := 0
	for _, s := range senders {
		sent += len(s.sent)
	}
	if sent != messages {
		t.Fatalf("sent %d messages, want %d (duplicate or lost delivery)", sent, messages)
	}
	var sentRows, logRows int
	if err := owner.QueryRow(ctx, `SELECT count(*) FILTER (WHERE status='sent'), (SELECT count(*) FROM outbox_send_log) FROM outbox_message`).Scan(&sentRows, &logRows); err != nil {
		t.Fatal(err)
	}
	if sentRows != messages || logRows != messages {
		t.Fatalf("sent=%d log=%d, want %d each", sentRows, logRows, messages)
	}
}
