package scheduling

// AH-GOV-003A: administrative updates and deterministic concurrency proofs.

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// waitForAdvisoryWaiter blocks until some transaction is waiting for an
// advisory lock, which makes the lock-ordering tests deterministic.
func waitForAdvisoryWaiter(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		var n int
		if err := pool.QueryRow(context.Background(),
			`SELECT count(*) FROM pg_locks WHERE locktype='advisory' AND NOT granted`).Scan(&n); err != nil {
			t.Fatalf("pg_locks: %v", err)
		}
		if n > 0 {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("timed out waiting for an advisory lock waiter")
}

func TestAH3AICSExport(t *testing.T) {
	f := requireDB(t)
	ctx := context.Background()
	created := mustCreate(t, f, input(1, 1, 1, spTime(16, 9), "ah3a-ics"))
	ics, err := f.svc.BookingICS(ctx, 1, created.ManageToken)
	if err != nil {
		t.Fatalf("ics: %v", err)
	}
	for _, want := range []string{
		"BEGIN:VCALENDAR\r\n", "BEGIN:VEVENT\r\n",
		fmt.Sprintf("UID:booking-%d@entretempo.local\r\n", created.Booking.ID),
		"DTSTART:", "DTEND:", "SUMMARY:", "STATUS:CONFIRMED", "END:VCALENDAR\r\n",
	} {
		if !strings.Contains(ics, want) {
			t.Errorf("missing %q in:\n%s", want, ics)
		}
	}
	if strings.Contains(ics, "RRULE") {
		t.Error("recurrence exported although recurring bookings do not exist")
	}
	if _, err := f.svc.BookingICS(ctx, 1, "not-a-token"); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("invalid token: %v", err)
	}
}

func TestFoldICSObeysOctetLimit(t *testing.T) {
	line := "SUMMARY:" + strings.Repeat("á", 100)
	folded := foldICS(line)
	for _, l := range strings.Split(folded, "\r\n") {
		if len(l) > 75 {
			t.Fatalf("line has %d octets: %q", len(l), l)
		}
	}
	if strings.ReplaceAll(folded, "\r\n ", "") != line {
		t.Fatal("unfolding does not restore the original line")
	}
	if got := icsEscape("a,b;c\\d\ne"); got != `a\,b\;c\\d\ne` {
		t.Fatalf("escape = %q", got)
	}
}

func TestAH3AListResponsesAreArrays(t *testing.T) {
	f := requireDB(t)
	ctx := context.Background()
	from := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	to := from.Add(24 * time.Hour)
	bookings, err := f.svc.ListBookings(ctx, f.admin, BookingListOptions{From: from, To: to})
	if err != nil {
		t.Fatal(err)
	}
	if bookings == nil {
		t.Fatal("ListBookings returned nil: it would serialize as JSON null")
	}
	customers, err := f.svc.SearchCustomers(ctx, f.admin, "ninguém", 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if customers == nil {
		t.Fatal("SearchCustomers returned nil: it would serialize as JSON null")
	}
	day := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	slots, _, err := f.svc.Availability(ctx, 1, 1, 1, day, day)
	if err != nil {
		t.Fatal(err)
	}
	if slots == nil {
		t.Fatal("Availability returned nil: it would serialize as JSON null")
	}
	services, err := f.svc.PublicServices(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if services == nil {
		t.Fatal("PublicServices returned nil")
	}
}

func TestAH3AUpdateServiceAndProfessional(t *testing.T) {
	f := requireDB(t)
	ctx := context.Background()

	duration := 45
	svc, err := f.svc.UpdateService(ctx, f.admin, 1, ServicePatch{Duration: &duration})
	if err != nil || svc.Duration != 45 {
		t.Fatalf("update service: %+v err=%v", svc, err)
	}
	res := mustCreate(t, f, input(1, 1, 1, spTime(5, 9), "ah3a-upd"))
	if got := res.Booking.EndAt.Sub(res.Booking.StartAt); got != 45*time.Minute {
		t.Fatalf("booking duration = %v, want 45m", got)
	}
	bad := 0
	if _, err := f.svc.UpdateService(ctx, f.admin, 1, ServicePatch{Duration: &bad}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("invalid duration: %v", err)
	}
	if _, err := f.svc.UpdateService(ctx, f.admin2, 1, ServicePatch{Duration: &duration}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-organization update: %v", err)
	}

	tz := "Europe/Lisbon"
	pro, err := f.svc.UpdateProfessional(ctx, f.admin, 1, ProfessionalPatch{Timezone: &tz})
	if err != nil || pro.Timezone != tz {
		t.Fatalf("update professional: %+v err=%v", pro, err)
	}
	if _, err := f.svc.UpdateProfessional(ctx, f.admin, 1, ProfessionalPatch{Timezone: stringPtr("Mars/Olympus")}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("invalid timezone: %v", err)
	}

	inactive := false
	if _, err := f.svc.UpdateProfessional(ctx, f.admin, 2, ProfessionalPatch{Active: &inactive}); err != nil {
		t.Fatalf("deactivate: %v", err)
	}
	if _, err := f.svc.Create(ctx, input(1, 2, 1, spTime(6, 9), "ah3a-inactive")); !errors.Is(err, ErrInactive) {
		t.Fatalf("booking with inactive provider: %v", err)
	}
}

func stringPtr(v string) *string { return &v }

func TestAH3AAvailabilityChangeVersusBooking(t *testing.T) {
	f := requireDB(t)
	ctx := context.Background()
	day := time.Date(2027, 1, 15, 0, 0, 0, 0, time.UTC)

	// The availability change holds the provider lock and inserts an
	// exception, then commits. The booking must wait and then see it.
	tx, err := f.owner.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(1, 1)`); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO availability_exception(organization_id, provider_id, date, kind, reason)
		VALUES (1,1,$1,'unavailable','race')`, day); err != nil {
		t.Fatal(err)
	}

	bookDone := make(chan error, 1)
	go func() {
		_, err := f.svc.Create(ctx, input(1, 1, 1, spTime(15, 9), "ah3a-race"))
		bookDone <- err
	}()
	waitForAdvisoryWaiter(t, f.owner)
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if err := <-bookDone; !errors.Is(err, ErrConflict) {
		t.Fatalf("booking after committed exception: %v", err)
	}

	// The real CreateException path must also wait for the provider lock.
	tx2, err := f.owner.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx2.Rollback(ctx)
	if _, err := tx2.Exec(ctx, `SELECT pg_advisory_xact_lock(1, 1)`); err != nil {
		t.Fatal(err)
	}
	excDone := make(chan error, 1)
	go func() {
		excDone <- f.svc.CreateException(ctx, f.admin, 1, day.AddDate(0, 0, 1), "unavailable", nil, nil, "serialized")
	}()
	waitForAdvisoryWaiter(t, f.owner)
	if err := tx2.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if err := <-excDone; err != nil {
		t.Fatalf("create exception after lock release: %v", err)
	}
}

func TestAH3AAdministrativeUpdatesSerialize(t *testing.T) {
	f := requireDB(t)
	ctx := context.Background()

	t.Run("professional update waits for provider lock", func(t *testing.T) {
		tx, err := f.owner.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx)
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(1, 1)`); err != nil {
			t.Fatal(err)
		}
		name := "Ana Renomeada"
		done := make(chan error, 1)
		go func() {
			_, err := f.svc.UpdateProfessional(ctx, f.admin, 1, ProfessionalPatch{DisplayName: &name})
			done <- err
		}()
		waitForAdvisoryWaiter(t, f.owner)
		if err := tx.Commit(ctx); err != nil {
			t.Fatal(err)
		}
		if err := <-done; err != nil {
			t.Fatalf("update after lock release: %v", err)
		}
	})

	t.Run("service update waits for organization lock", func(t *testing.T) {
		tx, err := f.owner.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx)
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock_shared(1, 0)`); err != nil {
			t.Fatal(err)
		}
		after := 5
		done := make(chan error, 1)
		go func() {
			_, err := f.svc.UpdateService(ctx, f.admin, 1, ServicePatch{BufferAfter: &after})
			done <- err
		}()
		waitForAdvisoryWaiter(t, f.owner)
		if err := tx.Commit(ctx); err != nil {
			t.Fatal(err)
		}
		if err := <-done; err != nil {
			t.Fatalf("update after lock release: %v", err)
		}
	})
}
