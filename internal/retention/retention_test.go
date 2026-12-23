package retention

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"appointmenthub.local/app/internal/migrate"
	"appointmenthub.local/app/migrations"
)

func TestRetentionIntegration(t *testing.T) {
	ownerDSN := os.Getenv("TEST_MIGRATION_URL")
	if ownerDSN == "" {
		t.Skip("TEST_MIGRATION_URL is required (PostgreSQL)")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, ownerDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if _, err := migrate.New(pool, migrations.FS).Up(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `TRUNCATE session, password_reset_token, idempotency_key,
		outbox_send_log, outbox_message, booking_token, worker_heartbeat, organization RESTART IDENTITY CASCADE;
		TRUNCATE app.rate_limit_bucket`); err != nil {
		t.Fatal(err)
	}

	now := time.Now()
	var orgID, userID, providerID, serviceID, customerID, bookingID int64
	if err := pool.QueryRow(ctx, `INSERT INTO organization(name, slug) VALUES ('Ret Org','ret-org') RETURNING id`).Scan(&orgID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO app_user(organization_id,email,password_hash,role) VALUES ($1,'ret@example.test','x','admin') RETURNING id`, orgID).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO professional(organization_id,display_name,timezone) VALUES ($1,'P','UTC') RETURNING id`, orgID).Scan(&providerID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO service(organization_id,name,duration_minutes) VALUES ($1,'S',30) RETURNING id`, orgID).Scan(&serviceID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO customer(organization_id,name,email) VALUES ($1,'C','c@example.test') RETURNING id`, orgID).Scan(&customerID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO booking(organization_id,provider_id,service_id,customer_id,start_at,end_at,occupied,provider_timezone_snapshot)
		VALUES ($1,$2,$3,$4,'2027-01-05T12:00Z','2027-01-05T12:30Z',tstzrange('2027-01-05T12:00Z','2027-01-05T12:30Z','[)'),'UTC') RETURNING id`,
		orgID, providerID, serviceID, customerID).Scan(&bookingID); err != nil {
		t.Fatal(err)
	}

	// old / expired rows (must go) and fresh rows (must stay)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	exec(`INSERT INTO session(user_id,token_hash,csrf_hash,absolute_expires_at,idle_expires_at,revoked_at)
		VALUES ($1,'\\x01','\\x02',$2,$2,$3)`, userID, now.Add(-2*time.Hour), now.Add(-2*time.Hour))
	exec(`INSERT INTO session(user_id,token_hash,csrf_hash,absolute_expires_at,idle_expires_at)
		VALUES ($1,'\\x03','\\x04',$2,$2)`, userID, now.Add(2*time.Hour))
	exec(`INSERT INTO password_reset_token(user_id,token_hash,expires_at,used_at)
		VALUES ($1,'\\x05',$2,$3)`, userID, now.Add(-time.Hour), now.Add(-time.Hour))
	exec(`INSERT INTO password_reset_token(user_id,token_hash,expires_at)
		VALUES ($1,'\\x06',$2)`, userID, now.Add(time.Hour))
	exec(`INSERT INTO idempotency_key(organization_id,scope,key,request_hash,booking_id,expires_at)
		VALUES ($1,'booking:create','old','h',$2,$3)`, orgID, bookingID, now.Add(-time.Hour))
	exec(`INSERT INTO idempotency_key(organization_id,scope,key,request_hash,booking_id,expires_at)
		VALUES ($1,'booking:create','new','h',$2,$3)`, orgID, bookingID, now.Add(time.Hour))
	exec(`INSERT INTO outbox_message(organization_id,dedupe_key,kind,status,created_at)
		VALUES ($1,'old-sent','k','sent',$2)`, orgID, now.Add(-40*24*time.Hour))
	exec(`INSERT INTO outbox_message(organization_id,dedupe_key,kind,status,created_at)
		VALUES ($1,'old-pending','k','pending',$2)`, orgID, now.Add(-40*24*time.Hour))
	exec(`INSERT INTO outbox_message(organization_id,dedupe_key,kind,status,created_at)
		VALUES ($1,'new-sent','k','sent',$2)`, orgID, now.Add(-time.Hour))
	exec(`INSERT INTO outbox_send_log(outbox_id) SELECT id FROM outbox_message WHERE dedupe_key='old-sent'`)
	exec(`INSERT INTO booking_token(organization_id,booking_id,token_hash,scope,expires_at)
		VALUES ($1,$2,'\\x07','manage',$3)`, orgID, bookingID, now.Add(-60*24*time.Hour))
	exec(`INSERT INTO booking_token(organization_id,booking_id,token_hash,scope,expires_at)
		VALUES ($1,$2,'\\x08','manage',$3)`, orgID, bookingID, now.Add(time.Hour))
	exec(`INSERT INTO worker_heartbeat(name,last_seen_at) VALUES ('old', $1)`, now.Add(-8*24*time.Hour))
	exec(`INSERT INTO worker_heartbeat(name,last_seen_at) VALUES ('new', $1)`, now)
	exec(`INSERT INTO app.rate_limit_bucket(bucket_key,tokens,updated_at) VALUES ('old',$1,$2),('new',$1,$3)`, 1.0, now.Add(-48*time.Hour), now)

	policy := DefaultPolicy()
	report, err := Report(ctx, pool, now, policy)
	if err != nil {
		t.Fatal(err)
	}
	want := Counts{"session": 1, "password_reset_token": 1, "idempotency_key": 1, "outbox_send_log": 1, "outbox_message": 1, "booking_token": 1, "worker_heartbeat": 1, "rate_limit_bucket": 1}
	for name, n := range want {
		if report[name] != n {
			t.Errorf("report[%s] = %d, want %d", name, report[name], n)
		}
	}
	// dry run must not delete
	var sessions int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM session`).Scan(&sessions); err != nil || sessions != 2 {
		t.Fatalf("dry run deleted rows: sessions=%d err=%v", sessions, err)
	}

	applied, err := Apply(ctx, pool, now, policy)
	if err != nil {
		t.Fatal(err)
	}
	for name, n := range want {
		if applied[name] != n {
			t.Errorf("applied[%s] = %d, want %d", name, applied[name], n)
		}
	}
	remaining := map[string]struct {
		q    string
		want int
	}{
		"session":              {`SELECT count(*) FROM session`, 1},
		"password_reset_token": {`SELECT count(*) FROM password_reset_token`, 1},
		"idempotency_key":      {`SELECT count(*) FROM idempotency_key`, 1},
		"outbox_message":       {`SELECT count(*) FROM outbox_message`, 2}, // old-pending is kept
		"outbox_send_log":      {`SELECT count(*) FROM outbox_send_log`, 0},
		"booking_token":        {`SELECT count(*) FROM booking_token`, 1},
		"worker_heartbeat":     {`SELECT count(*) FROM worker_heartbeat`, 1},
		"rate_limit_bucket":    {`SELECT count(*) FROM app.rate_limit_bucket`, 1},
	}
	for name, c := range remaining {
		var n int
		if err := pool.QueryRow(ctx, c.q).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != c.want {
			t.Errorf("%s remaining = %d, want %d", name, n, c.want)
		}
	}
	var oldSent int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM outbox_message WHERE dedupe_key='old-sent'`).Scan(&oldSent); err != nil || oldSent != 0 {
		t.Errorf("terminal old outbox message was not deleted: %d err=%v", oldSent, err)
	}
	kept, err := Retained(ctx, pool)
	if err != nil {
		t.Fatal(err)
	}
	if kept["customer"] != 1 || kept["booking"] != 1 || kept["outbox_pending"] != 1 {
		t.Errorf("retained counts unexpected: %v", kept)
	}
}
