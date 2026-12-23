package scheduling

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"appointmenthub.local/app/internal/authz"
	"appointmenthub.local/app/internal/database"
	"appointmenthub.local/app/internal/migrate"
	"appointmenthub.local/app/migrations"
)

var testNow = time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)

type fixture struct {
	svc    *Service
	app    *pgxpool.Pool
	owner  *pgxpool.Pool
	admin  *authz.Principal
	prof   *authz.Principal
	prof2  *authz.Principal
	admin2 *authz.Principal
}

func setupScheduling(t *testing.T) *fixture {
	t.Helper()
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
	if _, err := migrate.New(owner, migrations.FS).Up(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if _, err := owner.Exec(ctx, `TRUNCATE organization, app_user, session, password_reset_token,
		professional, service, service_provider, availability_rule, availability_exception, holiday,
		block, customer, booking, occupancy, booking_token, idempotency_key, outbox_message,
		outbox_send_log, worker_heartbeat, audit_log RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("truncate: %v", err)
	}
	app, err := pgxpool.New(ctx, appDSN)
	if err != nil {
		t.Fatalf("app pool: %v", err)
	}
	t.Cleanup(func() { app.Close(); owner.Close() })

	// Organizations, staff, providers, services, links, weekly rules.
	if _, err := owner.Exec(ctx, `
		INSERT INTO organization(id, name, slug, timezone) OVERRIDING SYSTEM VALUE VALUES
		  (1,'Org A','org-a','America/Sao_Paulo'),
		  (2,'Org B','org-b','America/Sao_Paulo');
		INSERT INTO app_user(id, organization_id, email, password_hash, role) OVERRIDING SYSTEM VALUE VALUES
		  (1,1,'admin@example.test','x','admin'),
		  (2,1,'prof@example.test','x','professional'),
		  (3,1,'prof2@example.test','x','professional'),
		  (4,2,'admin2@example.test','x','admin');
		INSERT INTO professional(id, organization_id, user_id, display_name, timezone) OVERRIDING SYSTEM VALUE VALUES
		  (1,1,2,'Ana Fictícia','America/Sao_Paulo'),
		  (2,1,3,'Bruno Fictício','America/Sao_Paulo'),
		  (3,1,NULL,'Nina Fictícia','America/New_York'),
		  (4,2,NULL,'Outra Org','America/Sao_Paulo');
		INSERT INTO service(id, organization_id, name, duration_minutes, buffer_before_minutes, buffer_after_minutes) OVERRIDING SYSTEM VALUE VALUES
		  (1,1,'Consultoria 60',60,0,15),
		  (2,1,'Sessão 60',60,15,0),
		  (3,1,'NY 60',60,0,0),
		  (4,2,'Serviço Org B',60,0,0),
		  (5,1,'Express 30',30,0,0);
		INSERT INTO service_provider(service_id, provider_id) VALUES
		  (1,1),(1,2),(2,1),(3,3),(4,4),(5,1);
		INSERT INTO availability_rule(organization_id, provider_id, weekday, start_local, end_local)
		SELECT o, p, w, '08:00', '18:00' FROM (VALUES (1,1),(1,2)) x(o,p), generate_series(0,6) w;
		INSERT INTO availability_rule(organization_id, provider_id, weekday, start_local, end_local)
		SELECT 1, 3, w, '00:00', '23:59' FROM generate_series(0,6) w;
		INSERT INTO availability_rule(organization_id, provider_id, weekday, start_local, end_local)
		SELECT 2, 4, w, '08:00', '18:00' FROM generate_series(0,6) w;
		UPDATE organization SET min_notice_minutes=0, max_advance_days=3650 WHERE id IN (1,2);
	`); err != nil {
		t.Fatalf("seed: %v", err)
	}

	pid1, pid2 := int64(1), int64(2)
	return &fixture{
		svc:    &Service{DB: &database.DB{Pool: app}, Engine: &Engine{Now: func() time.Time { return testNow }}, Now: func() time.Time { return testNow }},
		app:    app,
		owner:  owner,
		admin:  &authz.Principal{UserID: 1, OrganizationID: 1, Role: authz.RoleAdmin},
		prof:   &authz.Principal{UserID: 2, OrganizationID: 1, Role: authz.RoleProfessional, ProviderID: &pid1},
		prof2:  &authz.Principal{UserID: 3, OrganizationID: 1, Role: authz.RoleProfessional, ProviderID: &pid2},
		admin2: &authz.Principal{UserID: 4, OrganizationID: 2, Role: authz.RoleAdmin},
	}
}

func spTime(day int, hour int) time.Time {
	return time.Date(2027, 1, day, hour, 0, 0, 0, time.FixedZone("-03", -3*3600))
}

func input(orgID, providerID, serviceID int64, start time.Time, key string) CreateInput {
	return CreateInput{
		OrgID: orgID, ProviderID: providerID, ServiceID: serviceID, Start: start,
		CustomerName: "Cliente Fictício", CustomerEmail: "cliente@example.test",
		Source: "public", Role: "public", IdempotencyKey: key, RequestHash: "hash-" + key,
	}
}

func mustCreate(t *testing.T, f *fixture, in CreateInput) *CreateResult {
	t.Helper()
	res, err := f.svc.Create(context.Background(), in)
	if err != nil {
		t.Fatalf("Create(%s): %v", in.IdempotencyKey, err)
	}
	return res
}

func TestBookingDomainIntegration(t *testing.T) {
	f := setupScheduling(t)
	ctx := context.Background()

	t.Run("1 valid booking", func(t *testing.T) {
		res := mustCreate(t, f, input(1, 1, 1, spTime(5, 9), "t1"))
		if res.Booking.Status != "confirmed" || res.ManageToken == "" {
			t.Fatalf("unexpected: %+v", res)
		}
	})

	t.Run("2 outside working hours", func(t *testing.T) {
		_, err := f.svc.Create(ctx, input(1, 1, 1, spTime(5, 7), "t2"))
		if !errors.Is(err, ErrConflict) {
			t.Fatalf("expected conflict, got %v", err)
		}
	})

	t.Run("3 service not offered", func(t *testing.T) {
		_, err := f.svc.Create(ctx, input(1, 1, 3, spTime(5, 9), "t3"))
		if !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("expected invalid input, got %v", err)
		}
	})

	t.Run("4 partial overlap", func(t *testing.T) {
		_, err := f.svc.Create(ctx, input(1, 1, 1, spTime(5, 9).Add(30*time.Minute), "t4"))
		if !errors.Is(err, ErrConflict) {
			t.Fatalf("expected conflict, got %v", err)
		}
	})

	t.Run("5 adjacent intervals", func(t *testing.T) {
		mustCreate(t, f, input(1, 1, 5, spTime(6, 9), "t5a"))
		mustCreate(t, f, input(1, 1, 5, spTime(6, 9).Add(30*time.Minute), "t5b"))
	})

	t.Run("6 buffer blocks the next appointment", func(t *testing.T) {
		mustCreate(t, f, input(1, 1, 1, spTime(7, 9), "t6a"))
		_, err := f.svc.Create(ctx, input(1, 1, 1, spTime(7, 10), "t6b"))
		if !errors.Is(err, ErrConflict) {
			t.Fatalf("expected buffer conflict, got %v", err)
		}
	})

	t.Run("7 administrative block", func(t *testing.T) {
		if _, err := f.svc.CreateBlock(ctx, f.admin, 1, spTime(8, 14), spTime(8, 15), "teste"); err != nil {
			t.Fatalf("block: %v", err)
		}
		_, err := f.svc.Create(ctx, input(1, 1, 1, spTime(8, 14).Add(30*time.Minute), "t7"))
		if !errors.Is(err, ErrConflict) {
			t.Fatalf("expected conflict with block, got %v", err)
		}
	})

	t.Run("8 holiday and exception", func(t *testing.T) {
		if _, err := f.owner.Exec(ctx, `INSERT INTO holiday(organization_id, date, name) VALUES (1,'2027-01-09','Feriado Fictício')`); err != nil {
			t.Fatalf("holiday: %v", err)
		}
		_, err := f.svc.Create(ctx, input(1, 1, 1, spTime(9, 9), "t8a"))
		if !errors.Is(err, ErrConflict) {
			t.Fatalf("expected holiday conflict, got %v", err)
		}
		start, end := "09:00", "10:00"
		if err := f.svc.CreateException(ctx, f.admin, 1, time.Date(2027, 1, 10, 0, 0, 0, 0, time.UTC), "unavailable", &start, &end, "teste"); err != nil {
			t.Fatalf("exception: %v", err)
		}
		_, err = f.svc.Create(ctx, input(1, 1, 1, spTime(10, 9), "t8b"))
		if !errors.Is(err, ErrConflict) {
			t.Fatalf("expected exception conflict, got %v", err)
		}
	})

	t.Run("9-11 cancel valid, window and duplicate", func(t *testing.T) {
		res := mustCreate(t, f, input(1, 1, 1, spTime(11, 9), "t9"))
		if _, err := f.svc.Cancel(ctx, Actor{Principal: f.admin, OrgID: 1}, res.Booking.ID, "teste"); err != nil {
			t.Fatalf("cancel: %v", err)
		}
		again, err := f.svc.Cancel(ctx, Actor{Principal: f.admin, OrgID: 1}, res.Booking.ID, "")
		if err != nil || again.Status != "cancelled" {
			t.Fatalf("idempotent cancel: %v %+v", err, again)
		}

		res2 := mustCreate(t, f, input(1, 1, 1, spTime(12, 9), "t10"))
		later := spTime(12, 9).Add(-time.Hour)
		f.svc.Now = func() time.Time { return later }
		f.svc.Engine.Now = f.svc.Now
		defer func() { f.svc.Now = func() time.Time { return testNow }; f.svc.Engine.Now = f.svc.Now }()
		_, err = f.svc.Cancel(ctx, Actor{TokenRaw: res2.ManageToken, OrgID: 1}, res2.Booking.ID, "")
		if !errors.Is(err, ErrCancelWindow) {
			t.Fatalf("expected cancel window error, got %v", err)
		}
	})

	t.Run("12-13 reschedule valid and conflicting", func(t *testing.T) {
		a := mustCreate(t, f, input(1, 1, 1, spTime(13, 9), "t12a"))
		b := mustCreate(t, f, input(1, 1, 1, spTime(13, 11), "t12b"))
		res, err := f.svc.Reschedule(ctx, Actor{Principal: f.admin, OrgID: 1}, a.Booking.ID, spTime(13, 13), "")
		if err != nil || !res.Booking.StartAt.Equal(spTime(13, 13).UTC()) {
			t.Fatalf("valid reschedule: %v %+v", err, res)
		}
		_, err = f.svc.Reschedule(ctx, Actor{Principal: f.admin, OrgID: 1}, a.Booking.ID, b.Booking.StartAt, "")
		if !errors.Is(err, ErrConflict) {
			t.Fatalf("expected conflict, got %v", err)
		}
		got, err := loadBooking(ctx, f.owner, 1, a.Booking.ID)
		if err != nil || !got.StartAt.Equal(spTime(13, 13).UTC()) {
			t.Fatalf("original must be preserved: %v %+v", err, got)
		}
	})

	t.Run("14 transfer", func(t *testing.T) {
		res := mustCreate(t, f, input(1, 1, 1, spTime(14, 9), "t14"))
		moved, err := f.svc.Transfer(ctx, f.admin, res.Booking.ID, 2, "teste")
		if err != nil || moved.ProviderID != 2 {
			t.Fatalf("transfer: %v %+v", err, moved)
		}
	})

	t.Run("15 simultaneous opposite transfers", func(t *testing.T) {
		a := mustCreate(t, f, input(1, 1, 1, spTime(15, 9), "t15a"))
		b := mustCreate(t, f, input(1, 2, 1, spTime(16, 9), "t15b"))
		var wg sync.WaitGroup
		errs := make([]error, 2)
		wg.Add(2)
		go func() { defer wg.Done(); _, errs[0] = f.svc.Transfer(ctx, f.admin, a.Booking.ID, 2, "") }()
		go func() { defer wg.Done(); _, errs[1] = f.svc.Transfer(ctx, f.admin, b.Booking.ID, 1, "") }()
		wg.Wait()
		for i, err := range errs {
			if err != nil {
				t.Fatalf("transfer %d: %v", i, err)
			}
		}
	})

	t.Run("16 booking during global block", func(t *testing.T) {
		n, err := f.svc.CreateGlobalBlock(ctx, f.admin, spTime(17, 12), spTime(17, 13), "global")
		if err != nil || n != 3 {
			t.Fatalf("global block: %v n=%d", err, n)
		}
		_, err = f.svc.Create(ctx, input(1, 1, 1, spTime(17, 12).Add(30*time.Minute), "t16"))
		if !errors.Is(err, ErrConflict) {
			t.Fatalf("expected conflict, got %v", err)
		}
	})

	t.Run("17-18 idempotency", func(t *testing.T) {
		in := input(1, 1, 1, spTime(18, 9), "t17")
		first := mustCreate(t, f, in)
		second := mustCreate(t, f, in)
		if !second.Replayed || second.Booking.ID != first.Booking.ID {
			t.Fatalf("expected replay of %d, got %+v", first.Booking.ID, second)
		}
		in.RequestHash = "different"
		if _, err := f.svc.Create(ctx, in); !errors.Is(err, ErrIdempotencyReuse) {
			t.Fatalf("expected reuse error, got %v", err)
		}
	})

	t.Run("19 failure before commit rolls back", func(t *testing.T) {
		before, _ := f.svc.CountActiveBookings(ctx, 1)
		err := f.svc.DB.InTx(ctx, database.TenantContext{OrganizationID: 1, Role: "admin"}, func(tx pgx.Tx) error {
			var id int64
			if err := tx.QueryRow(ctx, `INSERT INTO booking(organization_id, provider_id, service_id, customer_id, start_at, end_at, occupied, provider_timezone_snapshot) OVERRIDING SYSTEM VALUE
				VALUES (1,1,1,(SELECT id FROM customer LIMIT 1), now(), now()+interval '1 hour', tstzrange(now(), now()+interval '1 hour'), 'America/Sao_Paulo') RETURNING id`).Scan(&id); err != nil {
				return err
			}
			return errors.New("boom")
		})
		if err == nil {
			t.Fatal("expected error")
		}
		after, _ := f.svc.CountActiveBookings(ctx, 1)
		if before != after {
			t.Fatalf("rows leaked: before=%d after=%d", before, after)
		}
	})

	t.Run("20 lost response after commit", func(t *testing.T) {
		in := input(1, 1, 1, spTime(19, 9), "t20")
		first := mustCreate(t, f, in)
		// The client never saw the response; it retries with the same key.
		second := mustCreate(t, f, in)
		if !second.Replayed || second.Booking.ID != first.Booking.ID {
			t.Fatalf("expected same booking, got %+v vs %+v", first, second)
		}
	})

	t.Run("21 other organization is not accessible", func(t *testing.T) {
		res := mustCreate(t, f, input(1, 1, 1, spTime(20, 9), "t21"))
		_, err := f.svc.Cancel(ctx, Actor{Principal: f.admin2, OrgID: 2}, res.Booking.ID, "")
		if !errors.Is(err, ErrNotFound) {
			t.Fatalf("expected not found, got %v", err)
		}
	})

	t.Run("22 privilege manipulation is blocked", func(t *testing.T) {
		in := input(1, 2, 1, spTime(21, 9), "t22")
		in.Role = "professional"
		in.ProviderScope = f.prof.ProviderID
		_, err := f.svc.Create(ctx, in)
		if !errors.Is(err, ErrForbidden) {
			t.Fatalf("expected forbidden by RLS, got %v", err)
		}
	})

	t.Run("23 concurrent distinct providers", func(t *testing.T) {
		var wg sync.WaitGroup
		errCh := make(chan error, 10)
		for i := 0; i < 10; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				provider := int64(1 + i%2)
				day := 22 + i/2
				_, err := f.svc.Create(ctx, input(1, provider, 1, spTime(day, 9), "t23-"+time.Duration(i).String()))
				errCh <- err
			}(i)
		}
		wg.Wait()
		close(errCh)
		for err := range errCh {
			if err != nil {
				t.Fatalf("concurrent create: %v", err)
			}
		}
	})

	t.Run("24 timezone change does not move instants", func(t *testing.T) {
		res := mustCreate(t, f, input(1, 1, 1, spTime(27, 9), "t24"))
		if _, err := f.owner.Exec(ctx, `UPDATE professional SET timezone='Europe/Lisbon' WHERE id=1`); err != nil {
			t.Fatalf("update tz: %v", err)
		}
		got, err := loadBooking(ctx, f.owner, 1, res.Booking.ID)
		if err != nil {
			t.Fatalf("load: %v", err)
		}
		if !got.StartAt.Equal(res.Booking.StartAt) || got.ProviderTimezone != "America/Sao_Paulo" {
			t.Fatalf("instant moved or snapshot changed: %+v vs %+v", got, res.Booking)
		}
	})

	t.Run("25 DST gap and fold", func(t *testing.T) {
		// 2027 US DST: spring forward Mar 14, fall back Nov 7.
		loc, _ := time.LoadLocation("America/New_York")
		springDate := time.Date(2027, 3, 14, 0, 0, 0, 0, time.UTC)
		springSlots, _, err := f.svc.Availability(ctx, 1, 3, 3, springDate, springDate)
		if err != nil {
			t.Fatalf("spring availability: %v", err)
		}
		for _, sl := range springSlots {
			local := sl.Start.In(loc)
			if local.Hour() == 2 {
				t.Fatalf("gap hour returned as a slot: %v", local)
			}
		}
		var has0130, has0330 bool
		for _, sl := range springSlots {
			local := sl.Start.In(loc)
			if local.Hour() == 1 && local.Minute() == 30 {
				has0130 = true
			}
			if local.Hour() == 3 && local.Minute() == 30 {
				has0330 = true
			}
		}
		if !has0130 || !has0330 {
			t.Fatalf("expected slots around the gap: 01:30=%v 03:30=%v", has0130, has0330)
		}
		validSpring := time.Date(2027, 3, 14, 3, 30, 0, 0, loc)
		if _, err := f.svc.Create(ctx, input(1, 3, 3, validSpring, "t25b")); err != nil {
			t.Fatalf("valid spring slot: %v", err)
		}

		fallDate := time.Date(2027, 11, 7, 0, 0, 0, 0, time.UTC)
		fallSlots, _, err := f.svc.Availability(ctx, 1, 3, 3, fallDate, fallDate)
		if err != nil {
			t.Fatalf("fall availability: %v", err)
		}
		foldEarly := time.Date(2027, 11, 7, 1, 30, 0, 0, loc)
		foldLate := foldEarly.Add(time.Hour)
		var hasEarly, hasLate bool
		for _, sl := range fallSlots {
			if sl.Start.Equal(foldEarly) {
				hasEarly = true
			}
			if sl.Start.Equal(foldLate) {
				hasLate = true
			}
		}
		if !hasEarly || !hasLate {
			t.Fatalf("fold must enumerate both instants: early=%v late=%v", hasEarly, hasLate)
		}
		if _, err := f.svc.Create(ctx, input(1, 3, 3, foldEarly, "t25c")); err != nil {
			t.Fatalf("fold early: %v", err)
		}
		if _, err := f.svc.Create(ctx, input(1, 3, 3, foldLate, "t25d")); err != nil {
			t.Fatalf("fold late: %v", err)
		}
	})
}

func TestRLSCrossOrganization(t *testing.T) {
	f := setupScheduling(t)
	ctx := context.Background()

	if _, err := f.owner.Exec(ctx, `
		INSERT INTO customer(id, organization_id, name, email) OVERRIDING SYSTEM VALUE VALUES (1,1,'Cliente A','a@example.test'),(2,2,'Cliente B','b@example.test');
		INSERT INTO booking(id, organization_id, provider_id, service_id, customer_id, start_at, end_at, occupied, provider_timezone_snapshot) OVERRIDING SYSTEM VALUE
		VALUES (1,1,1,1,1, now(), now()+interval '1 hour', tstzrange(now(), now()+interval '1 hour'), 'America/Sao_Paulo'),
		       (2,2,4,4,2, now(), now()+interval '1 hour', tstzrange(now(), now()+interval '1 hour'), 'America/Sao_Paulo');`); err != nil {
		t.Fatalf("seed: %v", err)
	}

	t.Run("select isolation and no GUC leakage across pool reuse", func(t *testing.T) {
		for i := 0; i < 3; i++ {
			if err := f.svc.DB.InTx(ctx, database.TenantContext{OrganizationID: 1, Role: "admin"}, func(tx pgx.Tx) error {
				var n int
				if err := tx.QueryRow(ctx, `SELECT count(*) FROM booking WHERE organization_id=2`).Scan(&n); err != nil {
					return err
				}
				if n != 0 {
					t.Fatalf("org 1 saw %d rows of org 2", n)
				}
				return nil
			}); err != nil {
				t.Fatalf("org1 tx: %v", err)
			}
			if err := f.svc.DB.InTx(ctx, database.TenantContext{OrganizationID: 2, Role: "admin"}, func(tx pgx.Tx) error {
				var n int
				if err := tx.QueryRow(ctx, `SELECT count(*) FROM booking WHERE organization_id=2`).Scan(&n); err != nil {
					return err
				}
				if n != 1 {
					t.Fatalf("org 2 should see its own row, saw %d", n)
				}
				return nil
			}); err != nil {
				t.Fatalf("org2 tx: %v", err)
			}
		}
	})

	t.Run("professional horizontal scope", func(t *testing.T) {
		if err := f.svc.DB.InTx(ctx, database.TenantContext{OrganizationID: 1, Role: "professional", ProviderID: f.prof.ProviderID}, func(tx pgx.Tx) error {
			var n int
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM booking WHERE provider_id=2`).Scan(&n); err != nil {
				return err
			}
			if n != 0 {
				t.Fatalf("professional saw another provider's rows: %d", n)
			}
			return nil
		}); err != nil {
			t.Fatalf("prof tx: %v", err)
		}
	})

	t.Run("cross-org insert/update/delete", func(t *testing.T) {
		err := f.svc.DB.InTx(ctx, database.TenantContext{OrganizationID: 1, Role: "admin"}, func(tx pgx.Tx) error {
			tag, err := tx.Exec(ctx, `UPDATE booking SET notes='hack' WHERE id=2`)
			if err != nil {
				return err
			}
			if tag.RowsAffected() != 0 {
				t.Fatalf("cross-org update affected %d rows", tag.RowsAffected())
			}
			tag, err = tx.Exec(ctx, `DELETE FROM booking WHERE id=2`)
			if err != nil {
				return err
			}
			if tag.RowsAffected() != 0 {
				t.Fatalf("cross-org delete affected %d rows", tag.RowsAffected())
			}
			_, err = tx.Exec(ctx, `INSERT INTO booking(organization_id, provider_id, service_id, customer_id, start_at, end_at, occupied, provider_timezone_snapshot) OVERRIDING SYSTEM VALUE
				VALUES (2,4,4,2, now(), now()+interval '1 hour', tstzrange(now(), now()+interval '1 hour'), 'America/Sao_Paulo')`)
			return err
		})
		if err == nil {
			t.Fatal("cross-org insert should violate RLS")
		}
	})
}
