package scheduling

// AH-GOV-003: database invariants and the booking lifecycle.

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

func expectSQLState(t *testing.T, err error, code string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected SQLSTATE %s, got no error", code)
	}
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		t.Fatalf("expected SQLSTATE %s, got %v", code, err)
	}
	if pgErr.Code != code {
		t.Fatalf("expected SQLSTATE %s, got %s (%v)", code, pgErr.Code, err)
	}
}

func TestAH3CrossTenantReferencesRejected(t *testing.T) {
	f := requireDB(t)
	ctx := context.Background()

	// A professional of org 1 cannot link the admin account of org 2.
	if _, err := f.owner.Exec(ctx,
		`INSERT INTO professional(id,organization_id,user_id,display_name,timezone) OVERRIDING SYSTEM VALUE VALUES (100,1,4,'cross-user','UTC')`); err == nil {
		t.Fatal("cross-organization user link was accepted")
	} else {
		expectSQLState(t, err, "23503")
	}

	// A service of org 2 cannot be offered by a provider of org 1.
	if _, err := f.owner.Exec(ctx, `INSERT INTO service_provider(service_id,provider_id) VALUES (4,1)`); err == nil {
		t.Fatal("cross-organization service_provider was accepted")
	} else {
		expectSQLState(t, err, "23514")
	}

	// A booking of org 1 cannot reference a provider of org 2.
	created := mustCreate(t, f, input(1, 1, 1, spTime(4, 9), "ah3-cross"))
	if _, err := f.owner.Exec(ctx, `
		INSERT INTO booking(organization_id,provider_id,service_id,customer_id,start_at,end_at,occupied,provider_timezone_snapshot)
		VALUES (1,4,1,$1,'2031-01-01T10:00Z','2031-01-01T11:00Z',tstzrange('2031-01-01T10:00Z','2031-01-01T11:00Z','[)'),'UTC')`,
		created.Booking.CustomerID); err == nil {
		t.Fatal("cross-organization booking was accepted")
	} else {
		expectSQLState(t, err, "23503")
	}
}

func TestAH3OccupancyReferenceAndUniqueness(t *testing.T) {
	f := requireDB(t)
	ctx := context.Background()
	created := mustCreate(t, f, input(1, 1, 1, spTime(5, 9), "ah3-occ"))
	id := created.Booking.ID

	// kind='hold' cannot carry a booking reference.
	if _, err := f.owner.Exec(ctx, `
		INSERT INTO occupancy(organization_id,provider_id,during,kind,booking_id)
		VALUES (1,1,tstzrange('2030-01-01T00:00Z','2030-01-01T01:00Z','[)'),'hold',$1)`, id); err == nil {
		t.Fatal("hold with booking_id was accepted")
	} else {
		expectSQLState(t, err, "23514")
	}

	// One active occupancy row per booking.
	if _, err := f.owner.Exec(ctx, `
		INSERT INTO occupancy(organization_id,provider_id,during,kind,booking_id)
		VALUES (1,2,tstzrange('2030-01-01T00:00Z','2030-01-01T01:00Z','[)'),'booking',$1)`, id); err == nil {
		t.Fatal("second active occupancy for the same booking was accepted")
	} else {
		expectSQLState(t, err, "23505")
	}

	// A block of org 1 is referenced as a block, never as a booking.
	blk, err := f.svc.CreateBlock(ctx, f.admin, 1, spTime(5, 12), spTime(5, 13), "manutenção")
	if err != nil {
		t.Fatalf("block: %v", err)
	}
	if _, err := f.owner.Exec(ctx, `
		INSERT INTO occupancy(organization_id,provider_id,during,kind,block_id)
		VALUES (1,1,tstzrange('2030-02-01T00:00Z','2030-02-01T01:00Z','[)'),'hold',$1)`, blk.ID); err == nil {
		t.Fatal("hold with block_id was accepted")
	} else {
		expectSQLState(t, err, "23514")
	}
}

func TestAH3BookingStatusMachine(t *testing.T) {
	f := requireDB(t)
	ctx := context.Background()
	created := mustCreate(t, f, input(1, 1, 1, spTime(6, 9), "ah3-status"))
	id := created.Booking.ID

	if _, err := f.owner.Exec(ctx, `UPDATE booking SET status='rescheduled' WHERE id=$1`, id); err == nil {
		t.Fatal("confirmed -> rescheduled was accepted")
	} else {
		expectSQLState(t, err, "23514")
	}
	if _, err := f.owner.Exec(ctx, `UPDATE booking SET status='cancelled' WHERE id=$1`, id); err == nil {
		t.Fatal("cancelled without cancelled_at was accepted")
	} else {
		expectSQLState(t, err, "23514")
	}
	if _, err := f.owner.Exec(ctx, `UPDATE booking SET status='completed' WHERE id=$1`, id); err != nil {
		t.Fatalf("confirmed -> completed: %v", err)
	}
	if _, err := f.owner.Exec(ctx, `UPDATE booking SET status='confirmed' WHERE id=$1`, id); err == nil {
		t.Fatal("completed -> confirmed was accepted")
	} else {
		expectSQLState(t, err, "23514")
	}

	// The ledger range must contain the service interval.
	var customerID int64
	if err := f.owner.QueryRow(ctx, `SELECT customer_id FROM booking WHERE id=$1`, id).Scan(&customerID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.owner.Exec(ctx, `
		INSERT INTO booking(organization_id,provider_id,service_id,customer_id,start_at,end_at,occupied,provider_timezone_snapshot)
		VALUES (1,1,1,$1,'2031-06-01T10:00Z','2031-06-01T11:00Z',tstzrange('2031-06-01T10:30Z','2031-06-01T11:30Z','[)'),'UTC')`, customerID); err == nil {
		t.Fatal("occupied not containing the service interval was accepted")
	} else {
		expectSQLState(t, err, "23514")
	}
}

func TestAH3BookingLifecycle(t *testing.T) {
	f := requireDB(t)
	ctx := context.Background()
	start := spTime(10, 9)
	created := mustCreate(t, f, input(1, 1, 1, start, "ah3-life"))
	id := created.Booking.ID

	// Before the appointment starts, closing is rejected.
	if _, err := f.svc.Complete(ctx, f.admin, id, "cedo demais"); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("complete before start: %v", err)
	}

	f.svc.Now = func() time.Time { return start.Add(2 * time.Hour) }
	b, err := f.svc.Complete(ctx, f.admin, id, "atendido")
	if err != nil || b.Status != "completed" {
		t.Fatalf("complete: %+v err=%v", b, err)
	}
	again, err := f.svc.Complete(ctx, f.admin, id, "repetido")
	if err != nil || again.Status != "completed" {
		t.Fatalf("idempotent complete: %+v err=%v", again, err)
	}
	if _, err := f.svc.NoShow(ctx, f.admin, id, ""); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("no-show after complete: %v", err)
	}

	events, err := f.svc.History(ctx, f.admin, id)
	if err != nil {
		t.Fatalf("history: %v", err)
	}
	seen := map[string]bool{}
	for _, e := range events {
		seen[e.Action] = true
	}
	if !seen["booking.confirmed"] || !seen["booking.completed"] {
		t.Fatalf("history missing lifecycle actions: %+v", seen)
	}

	if _, err := f.svc.GetBooking(ctx, f.admin, id); err != nil {
		t.Fatalf("admin get: %v", err)
	}
	if _, err := f.svc.GetBooking(ctx, f.admin2, id); !errors.Is(err, ErrNotFound) {
		t.Fatalf("foreign organization get: %v", err)
	}
	// Professional 2 does not own provider 1's agenda.
	if _, err := f.svc.Complete(ctx, f.prof2, id, ""); !errors.Is(err, ErrNotFound) && !errors.Is(err, ErrForbidden) {
		t.Fatalf("foreign provider complete: %v", err)
	}
}

func TestAH3PublicProviderDoesNotLeakUserID(t *testing.T) {
	f := requireDB(t)
	ctx := context.Background()
	list, err := f.svc.PublicProviders(ctx, 1, 1)
	if err != nil {
		t.Fatalf("public providers: %v", err)
	}
	if len(list) == 0 {
		t.Fatal("expected providers")
	}
	for _, p := range list {
		if p.UserID != nil {
			t.Fatalf("public provider %d leaked user_id=%d", p.ID, *p.UserID)
		}
	}
	adminList, err := f.svc.ListProfessionals(ctx, f.admin)
	if err != nil {
		t.Fatalf("admin professionals: %v", err)
	}
	hasLink := false
	for _, p := range adminList {
		if p.UserID != nil {
			hasLink = true
		}
	}
	if !hasLink {
		t.Fatal("admin should still see account links")
	}
}

func TestAH3PublicHistoryAndTokenRotation(t *testing.T) {
	f := requireDB(t)
	ctx := context.Background()
	in := input(1, 1, 1, spTime(13, 9), "ah3-public")
	in.Role = "public"
	created := mustCreate(t, f, in)
	if created.ManageToken == "" {
		t.Fatal("no manage token")
	}
	events, err := f.svc.HistoryByToken(ctx, 1, created.ManageToken)
	if err != nil || len(events) == 0 {
		t.Fatalf("history by token: %d events, err=%v", len(events), err)
	}

	res, err := f.svc.Reschedule(ctx, Actor{TokenRaw: created.ManageToken, OrgID: 1, IdempotencyKey: "ah3-rs"}, created.Booking.ID, spTime(13, 11), "mudança")
	if err != nil || res.ManageToken == "" {
		t.Fatalf("reschedule: %+v err=%v", res, err)
	}
	if _, err := f.svc.HistoryByToken(ctx, 1, created.ManageToken); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("old token after rotation: %v", err)
	}
	events, err = f.svc.HistoryByToken(ctx, 1, res.ManageToken)
	if err != nil {
		t.Fatalf("new token history: %v", err)
	}
	rotated := false
	for _, e := range events {
		if e.Action == "booking.rescheduled" {
			rotated = true
		}
	}
	if !rotated {
		t.Fatal("history missing booking.rescheduled")
	}

	if _, err := f.svc.Cancel(ctx, Actor{TokenRaw: res.ManageToken, OrgID: 1}, created.Booking.ID, "cliente"); err != nil {
		t.Fatalf("cancel: %v", err)
	}
	if _, err := f.svc.HistoryByToken(ctx, 1, res.ManageToken); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("token after cancel: %v", err)
	}
}

func TestAH3ConcurrentCancel(t *testing.T) {
	f := requireDB(t)
	ctx := context.Background()
	created := mustCreate(t, f, input(1, 1, 1, spTime(14, 9), "ah3-cancel"))
	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := range errs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, errs[i] = f.svc.Cancel(ctx, Actor{Principal: f.admin, OrgID: 1}, created.Booking.ID, "corrida")
		}(i)
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("cancel %d: %v", i, err)
		}
	}
	var status string
	var active int
	var audits int
	if err := f.owner.QueryRow(ctx, `SELECT status FROM booking WHERE id=$1`, created.Booking.ID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err := f.owner.QueryRow(ctx, `SELECT count(*) FROM occupancy WHERE booking_id=$1 AND released_at IS NULL`, created.Booking.ID).Scan(&active); err != nil {
		t.Fatal(err)
	}
	if err := f.owner.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE entity='booking' AND entity_id=$1 AND action='booking.cancelled'`, created.Booking.ID).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if status != "cancelled" || active != 0 || audits != 1 {
		t.Fatalf("status=%s active=%d audits=%d", status, active, audits)
	}
}

func TestAH3Settings(t *testing.T) {
	f := requireDB(t)
	ctx := context.Background()
	cur, err := f.svc.Settings(ctx, f.admin)
	if err != nil {
		t.Fatalf("settings: %v", err)
	}
	if cur.Timezone != "America/Sao_Paulo" || cur.CancelWindowHours != 24 || cur.RescheduleLimit != 1 {
		t.Fatalf("unexpected defaults: %+v", cur)
	}
	if _, err := f.svc.Settings(ctx, f.prof); !errors.Is(err, ErrForbidden) {
		t.Fatalf("professional settings: %v", err)
	}
	minutes, invalidTZ := 45, "Mars/Olympus"
	if _, err := f.svc.UpdateSettings(ctx, f.admin, SettingsPatch{Timezone: &invalidTZ}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("invalid timezone: %v", err)
	}
	updated, err := f.svc.UpdateSettings(ctx, f.admin, SettingsPatch{MinNoticeMinutes: &minutes})
	if err != nil || updated.MinNoticeMinutes != 45 {
		t.Fatalf("update: %+v err=%v", updated, err)
	}
}

func TestAH3RejectsPastBooking(t *testing.T) {
	f := requireDB(t)
	ctx := context.Background()
	past := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC) // before testNow
	if _, err := f.svc.Create(ctx, input(1, 1, 1, past, "ah3-past")); !errors.Is(err, ErrConflict) {
		t.Fatalf("past booking: %v", err)
	}
}

func TestAH3AvailabilityExceptionPreventsBooking(t *testing.T) {
	f := requireDB(t)
	ctx := context.Background()
	day := time.Date(2027, 1, 15, 0, 0, 0, 0, time.UTC)
	if err := f.svc.CreateException(ctx, f.admin, 1, day, "unavailable", nil, nil, "feriado local"); err != nil {
		t.Fatalf("exception: %v", err)
	}
	if _, err := f.svc.Create(ctx, input(1, 1, 1, spTime(15, 9), "ah3-exc")); !errors.Is(err, ErrConflict) {
		t.Fatalf("booking on an unavailable day: %v", err)
	}
}
