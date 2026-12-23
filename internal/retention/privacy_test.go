package retention

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"appointmenthub.local/app/internal/migrate"
	"appointmenthub.local/app/migrations"
)

func TestPrivacyIntegration(t *testing.T) {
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
	if _, err := pool.Exec(ctx, `TRUNCATE organization, worker_heartbeat RESTART IDENTITY CASCADE`); err != nil {
		t.Fatal(err)
	}

	var org1, org2, providerID, serviceID, c1, c2, b1, b2 int64
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	row := func(sql string, args ...any) int64 {
		t.Helper()
		var id int64
		if err := pool.QueryRow(ctx, sql, args...).Scan(&id); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
		return id
	}
	org1 = row(`INSERT INTO organization(name,slug) VALUES ('Org 1','priv-1') RETURNING id`)
	org2 = row(`INSERT INTO organization(name,slug) VALUES ('Org 2','priv-2') RETURNING id`)
	providerID = row(`INSERT INTO professional(organization_id,display_name,timezone) VALUES ($1,'P','UTC') RETURNING id`, org1)
	serviceID = row(`INSERT INTO service(organization_id,name,duration_minutes) VALUES ($1,'S',30) RETURNING id`, org1)
	c1 = row(`INSERT INTO customer(organization_id,name,email,phone,notes) VALUES ($1,'Cliente Um','um@example.test','123','nota') RETURNING id`, org1)
	c2 = row(`INSERT INTO customer(organization_id,name,email) VALUES ($1,'Cliente Dois','dois@example.test') RETURNING id`, org1)
	b1 = row(`INSERT INTO booking(organization_id,provider_id,service_id,customer_id,start_at,end_at,occupied,provider_timezone_snapshot,notes)
		VALUES ($1,$2,$3,$4,'2027-01-05T12:00Z','2027-01-05T12:30Z',tstzrange('2027-01-05T12:00Z','2027-01-05T12:30Z','[)'),'UTC','nota da reserva') RETURNING id`,
		org1, providerID, serviceID, c1)
	b2 = row(`INSERT INTO booking(organization_id,provider_id,service_id,customer_id,start_at,end_at,occupied,provider_timezone_snapshot,status,cancelled_at,cancellation_reason)
		VALUES ($1,$2,$3,$4,'2027-01-06T12:00Z','2027-01-06T12:30Z',tstzrange('2027-01-06T12:00Z','2027-01-06T12:30Z','[)'),'UTC','cancelled',now(),'motivo pessoal') RETURNING id`,
		org1, providerID, serviceID, c1)
	exec(`INSERT INTO outbox_message(organization_id,dedupe_key,kind,booking_id,recipient,payload)
		VALUES ($1,'priv-1','booking.confirmed',$2,'um@example.test','{"a":1}')`, org1, b1)
	exec(`INSERT INTO outbox_message(organization_id,dedupe_key,kind,booking_id,recipient,payload)
		VALUES ($1,'priv-2','booking.cancelled',$2,'um@example.test','{"b":2}')`, org1, b2)
	exec(`INSERT INTO audit_log(organization_id,actor_kind,action,entity,entity_id) VALUES ($1,'system','booking.confirmed','booking',$2)`, org1, b1)
	_ = org2

	export, err := ExportCustomer(ctx, pool, org1, c1)
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	if export.Customer.Email == nil || *export.Customer.Email != "um@example.test" {
		t.Fatalf("customer export: %+v", export.Customer)
	}
	if len(export.Bookings) != 2 || len(export.Outbox) != 2 || len(export.Audit) < 1 {
		t.Fatalf("export counts: bookings=%d outbox=%d audit=%d", len(export.Bookings), len(export.Outbox), len(export.Audit))
	}
	if _, err := ExportCustomer(ctx, pool, org2, c1); !errors.Is(err, ErrCustomerNotFound) {
		t.Fatalf("cross-organization export: %v", err)
	}

	// Dry run must not change anything.
	counts, err := AnonymizeCustomer(ctx, pool, org1, c1, false)
	if err != nil {
		t.Fatalf("dry run: %v", err)
	}
	if counts["customer"] != 1 || counts["booking"] != 2 || counts["outbox_message"] != 2 {
		t.Fatalf("dry-run counts: %v", counts)
	}
	var email *string
	if err := pool.QueryRow(ctx, `SELECT email::text FROM customer WHERE id=$1`, c1).Scan(&email); err != nil {
		t.Fatal(err)
	}
	if email == nil {
		t.Fatal("dry run anonymized the customer")
	}

	counts, err = AnonymizeCustomer(ctx, pool, org1, c1, true)
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	var name string
	var anonymized bool
	if err := pool.QueryRow(ctx, `SELECT name, anonymized_at IS NOT NULL FROM customer WHERE id=$1`, c1).Scan(&name, &anonymized); err != nil {
		t.Fatal(err)
	}
	if name != "Cliente anonimizado" || !anonymized {
		t.Fatalf("customer after: name=%q anonymized=%v", name, anonymized)
	}
	var notes, reason *string
	var pending int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM booking WHERE customer_id=$1 AND (notes IS NOT NULL OR cancellation_reason IS NOT NULL)`, c1).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if pending != 0 {
		t.Fatalf("%d bookings kept notes or reasons", pending)
	}
	_ = notes
	_ = reason
	var recipients int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM outbox_message WHERE recipient IS NOT NULL OR payload <> '{}'::jsonb`).Scan(&recipients); err != nil {
		t.Fatal(err)
	}
	if recipients != 0 {
		t.Fatalf("%d outbox messages kept personal data", recipients)
	}
	var audits int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE action='customer.anonymized'`).Scan(&audits); err != nil || audits != 1 {
		t.Fatalf("anonymize audit: %d err=%v", audits, err)
	}

	if _, err := DeleteCustomer(ctx, pool, org1, c1, true); !errors.Is(err, ErrCustomerHasBookings) {
		t.Fatalf("delete with bookings: %v", err)
	}
	if _, err := DeleteCustomer(ctx, pool, org1, c2, false); err != nil {
		t.Fatalf("delete dry run: %v", err)
	}
	var exists bool
	if err := pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM customer WHERE id=$1)`, c2).Scan(&exists); err != nil || !exists {
		t.Fatalf("dry run deleted c2: exists=%v err=%v", exists, err)
	}
	if _, err := DeleteCustomer(ctx, pool, org1, c2, true); err != nil {
		t.Fatalf("delete apply: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM customer WHERE id=$1)`, c2).Scan(&exists); err != nil || exists {
		t.Fatalf("c2 still exists: %v", err)
	}
	if _, err := DeleteCustomer(ctx, pool, org1, 999999, true); !errors.Is(err, ErrCustomerNotFound) {
		t.Fatalf("unknown customer: %v", err)
	}
}
