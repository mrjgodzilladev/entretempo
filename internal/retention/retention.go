// Package retention implements a conservative, operator-run purge of expired
// operational data. It never deletes customer identity, bookings or audit rows:
// those require a homologated policy. It is not exposed over HTTP.
package retention

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Policy holds the conservative defaults. They are operational, not legal,
// deadlines, and must be reviewed before any real data is used.
type Policy struct {
	SessionGrace         time.Duration // after expiry/revocation
	ResetTokenGrace      time.Duration
	IdempotencyGrace     time.Duration
	OutboxRetention      time.Duration // after a terminal state
	BookingTokenGrace    time.Duration // after expiry (keeps lost-response recovery safe)
	HeartbeatRetention   time.Duration
	RateBucketRetention  time.Duration
	MFAChallengeGrace    time.Duration
	MFARecoveryRetention time.Duration
}

// DefaultPolicy mirrors provisional D9 where it exists (30 days for outbox) and
// is deliberately short for ephemeral rows.
func DefaultPolicy() Policy {
	return Policy{
		SessionGrace:         1 * time.Hour,
		ResetTokenGrace:      0,
		IdempotencyGrace:     0,
		OutboxRetention:      30 * 24 * time.Hour,
		BookingTokenGrace:    30 * 24 * time.Hour,
		HeartbeatRetention:   7 * 24 * time.Hour,
		RateBucketRetention:  24 * time.Hour,
		MFAChallengeGrace:    1 * time.Hour,
		MFARecoveryRetention: 30 * 24 * time.Hour,
	}
}

// Counts is the number of rows per target.
type Counts map[string]int64

type target struct {
	name      string
	countSQL  string
	deleteSQL string
	arg       time.Time
}

func targets(now time.Time, p Policy) []target {
	return []target{
		{
			name: "session",
			countSQL: `SELECT count(*) FROM session
				WHERE (revoked_at IS NOT NULL AND revoked_at < $1) OR absolute_expires_at < $1`,
			deleteSQL: `DELETE FROM session
				WHERE (revoked_at IS NOT NULL AND revoked_at < $1) OR absolute_expires_at < $1`,
			arg: now.Add(-p.SessionGrace),
		},
		{
			name:     "password_reset_token",
			countSQL: `SELECT count(*) FROM password_reset_token WHERE used_at IS NOT NULL OR expires_at < $1`,
			deleteSQL: `DELETE FROM password_reset_token
				WHERE used_at IS NOT NULL OR expires_at < $1`,
			arg: now.Add(-p.ResetTokenGrace),
		},
		{
			name:      "idempotency_key",
			countSQL:  `SELECT count(*) FROM idempotency_key WHERE expires_at < $1`,
			deleteSQL: `DELETE FROM idempotency_key WHERE expires_at < $1`,
			arg:       now.Add(-p.IdempotencyGrace),
		},
		{
			name: "outbox_send_log",
			countSQL: `SELECT count(*) FROM outbox_send_log l JOIN outbox_message m ON m.id=l.outbox_id
				WHERE m.status IN ('sent','dead','superseded') AND m.created_at < $1`,
			deleteSQL: `DELETE FROM outbox_send_log l USING outbox_message m
				WHERE m.id=l.outbox_id AND m.status IN ('sent','dead','superseded') AND m.created_at < $1`,
			arg: now.Add(-p.OutboxRetention),
		},
		{
			name: "outbox_message",
			countSQL: `SELECT count(*) FROM outbox_message
				WHERE status IN ('sent','dead','superseded') AND created_at < $1`,
			deleteSQL: `DELETE FROM outbox_message
				WHERE status IN ('sent','dead','superseded') AND created_at < $1`,
			arg: now.Add(-p.OutboxRetention),
		},
		{
			name:      "booking_token",
			countSQL:  `SELECT count(*) FROM booking_token WHERE expires_at < $1`,
			deleteSQL: `DELETE FROM booking_token WHERE expires_at < $1`,
			arg:       now.Add(-p.BookingTokenGrace),
		},
		{
			name:      "worker_heartbeat",
			countSQL:  `SELECT count(*) FROM worker_heartbeat WHERE last_seen_at < $1`,
			deleteSQL: `DELETE FROM worker_heartbeat WHERE last_seen_at < $1`,
			arg:       now.Add(-p.HeartbeatRetention),
		},
		{
			name:      "rate_limit_bucket",
			countSQL:  `SELECT count(*) FROM app.rate_limit_bucket WHERE updated_at < $1`,
			deleteSQL: `DELETE FROM app.rate_limit_bucket WHERE updated_at < $1`,
			arg:       now.Add(-p.RateBucketRetention),
		},
		{
			name:      "mfa_challenge",
			countSQL:  `SELECT count(*) FROM mfa_challenge WHERE expires_at < $1`,
			deleteSQL: `DELETE FROM mfa_challenge WHERE expires_at < $1`,
			arg:       now.Add(-p.MFAChallengeGrace),
		},
		{
			name:      "mfa_recovery_code",
			countSQL:  `SELECT count(*) FROM mfa_recovery_code WHERE used_at IS NOT NULL AND used_at < $1`,
			deleteSQL: `DELETE FROM mfa_recovery_code WHERE used_at IS NOT NULL AND used_at < $1`,
			arg:       now.Add(-p.MFARecoveryRetention),
		},
	}
}

// Report counts what Apply would delete, without deleting.
func Report(ctx context.Context, pool *pgxpool.Pool, now time.Time, p Policy) (Counts, error) {
	out := Counts{}
	for _, t := range targets(now, p) {
		var n int64
		if err := pool.QueryRow(ctx, t.countSQL, t.arg).Scan(&n); err != nil {
			return nil, fmt.Errorf("retention count %s: %w", t.name, err)
		}
		out[t.name] = n
	}
	return out, nil
}

// Apply deletes in one transaction. It runs with the migration/owner role as an
// operator command, never as the HTTP runtime.
func Apply(ctx context.Context, pool *pgxpool.Pool, now time.Time, p Policy) (Counts, error) {
	out := Counts{}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	for _, t := range targets(now, p) {
		tag, err := tx.Exec(ctx, t.deleteSQL, t.arg)
		if err != nil {
			return nil, fmt.Errorf("retention delete %s: %w", t.name, err)
		}
		out[t.name] = tag.RowsAffected()
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return out, nil
}

// Retained reports data that is intentionally NOT purged automatically and
// needs a homologated policy: customer identities, bookings, audit trail and
// pending outbox messages.
func Retained(ctx context.Context, pool *pgxpool.Pool) (Counts, error) {
	out := Counts{}
	queries := map[string]string{
		"customer":            `SELECT count(*) FROM customer`,
		"customer_anonymized": `SELECT count(*) FROM customer WHERE anonymized_at IS NOT NULL`,
		"booking":             `SELECT count(*) FROM booking`,
		"audit_log":           `SELECT count(*) FROM audit_log`,
		"outbox_pending":      `SELECT count(*) FROM outbox_message WHERE status IN ('pending','leased')`,
	}
	for name, q := range queries {
		var n int64
		if err := pool.QueryRow(ctx, q).Scan(&n); err != nil {
			return nil, fmt.Errorf("retained %s: %w", name, err)
		}
		out[name] = n
	}
	return out, nil
}
