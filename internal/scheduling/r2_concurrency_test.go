package scheduling

// AH-GOV-002 R2 independent concurrency verification.
//
// This test is opt-in (R2_CONCURRENCY=1) so the normal suite stays fast. It
// drives the real application service against a real PostgreSQL database and
// verifies the persisted state directly with the owner connection, not only the
// service return values.

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"sync"
	"testing"
	"time"
)

func requireR2(t *testing.T) *fixture {
	t.Helper()
	if os.Getenv("R2_CONCURRENCY") != "1" {
		t.Skip("R2_CONCURRENCY=1 not set")
	}
	return setupScheduling(t)
}

// checkInvariants asserts the persisted booking/occupancy invariants and fails
// with a diagnostic when any is violated.
func checkInvariants(t *testing.T, f *fixture) {
	t.Helper()
	ctx := context.Background()
	cases := []struct {
		name string
		sql  string
	}{
		{"no overlapping active occupancy", `
			SELECT count(*) FROM occupancy a JOIN occupancy b ON a.id < b.id
			 WHERE a.released_at IS NULL AND b.released_at IS NULL
			   AND a.organization_id=b.organization_id AND a.provider_id=b.provider_id
			   AND a.during && b.during`},
		{"confirmed booking without active occupancy", `
			SELECT count(*) FROM booking b
			 WHERE b.status='confirmed'
			   AND NOT EXISTS (SELECT 1 FROM occupancy o WHERE o.booking_id=b.id AND o.released_at IS NULL)`},
		{"confirmed booking occupancy differs from booking.occupied", `
			SELECT count(*) FROM booking b JOIN occupancy o ON o.booking_id=b.id
			 WHERE b.status='confirmed' AND o.released_at IS NULL AND o.during <> b.occupied`},
		{"active occupancy for non-confirmed booking", `
			SELECT count(*) FROM occupancy o JOIN booking b ON b.id=o.booking_id
			 WHERE o.released_at IS NULL AND b.status <> 'confirmed'`},
		{"released occupancy for confirmed booking", `
			SELECT count(*) FROM occupancy o JOIN booking b ON b.id=o.booking_id
			 WHERE o.released_at IS NOT NULL AND b.status='confirmed'`},
		{"duplicate active occupancy per booking", `
			SELECT count(*) FROM (
				SELECT booking_id FROM occupancy
				 WHERE released_at IS NULL AND booking_id IS NOT NULL
				 GROUP BY booking_id HAVING count(*) > 1) d`},
	}
	for _, c := range cases {
		var n int64
		if err := f.owner.QueryRow(ctx, c.sql).Scan(&n); err != nil {
			t.Fatalf("%s: query: %v", c.name, err)
		}
		if n != 0 {
			t.Errorf("INVARIANT VIOLATED: %s = %d", c.name, n)
		}
	}
}

func (f *fixture) activeOccupancy(t *testing.T, providerID int64) int64 {
	t.Helper()
	var n int64
	if err := f.owner.QueryRow(context.Background(),
		`SELECT count(*) FROM occupancy WHERE released_at IS NULL AND provider_id=$1`, providerID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func (f *fixture) reset(t *testing.T) {
	t.Helper()
	if _, err := f.owner.Exec(context.Background(), `TRUNCATE occupancy, booking, block, customer, booking_token,
		idempotency_key, outbox_message, audit_log RESTART IDENTITY CASCADE`); err != nil {
		t.Fatal(err)
	}
}

// TestR2SameSlot races many independent clients for one slot.
func TestR2SameSlot(t *testing.T) {
	f := requireR2(t)
	ctx := context.Background()
	for _, n := range []int{10, 50, 100} {
		t.Run(strconv.Itoa(n)+"-clients", func(t *testing.T) {
			f.reset(t)
			start := spTime(5, 9)
			var wg sync.WaitGroup
			errs := make([]error, n)
			for i := 0; i < n; i++ {
				wg.Add(1)
				go func(i int) {
					defer wg.Done()
					in := input(1, 1, 1, start, fmt.Sprintf("same-%d-%d", n, i))
					_, errs[i] = f.svc.Create(ctx, in)
				}(i)
			}
			wg.Wait()
			ok, conflicts, other := 0, 0, 0
			for _, err := range errs {
				switch {
				case err == nil:
					ok++
				case errors.Is(err, ErrConflict):
					conflicts++
				default:
					other++
					t.Logf("unexpected error: %v", err)
				}
			}
			t.Logf("clients=%d accepted=%d conflict=%d other=%d", n, ok, conflicts, other)
			if ok != 1 {
				t.Errorf("expected exactly 1 accepted booking, got %d", ok)
			}
			if other != 0 {
				t.Errorf("expected no unexpected errors, got %d", other)
			}
			if got := f.activeOccupancy(t, 1); got != 1 {
				t.Errorf("expected 1 active occupancy, got %d", got)
			}
			checkInvariants(t, f)
		})
	}
}

// TestR2SameIdempotencyKey races identical retries of one logical request.
func TestR2SameIdempotencyKey(t *testing.T) {
	f := requireR2(t)
	ctx := context.Background()
	f.reset(t)
	start := spTime(5, 9)
	const n = 50
	var wg sync.WaitGroup
	errs := make([]error, n)
	results := make([]*CreateResult, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			in := input(1, 1, 1, start, "idem-shared-key")
			results[i], errs[i] = f.svc.Create(ctx, in)
		}(i)
	}
	wg.Wait()
	created, replayed := 0, 0
	for _, err := range errs {
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	}
	var bookingID int64
	for _, res := range results {
		if res == nil {
			continue
		}
		if res.Replayed {
			replayed++
		} else {
			created++
		}
		if bookingID == 0 {
			bookingID = res.Booking.ID
		} else if res.Booking.ID != bookingID {
			t.Errorf("replay returned different booking %d != %d", res.Booking.ID, bookingID)
		}
	}
	t.Logf("clients=%d created=%d replayed=%d", n, created, replayed)
	if created != 1 || replayed != n-1 {
		t.Errorf("expected 1 created + %d replays, got %d + %d", n-1, created, replayed)
	}
	checkInvariants(t, f)
}

// TestR2PartialOverlapAndAdjacency verifies overlap rejection and half-open adjacency.
func TestR2PartialOverlapAndAdjacency(t *testing.T) {
	f := requireR2(t)
	ctx := context.Background()
	f.reset(t)
	// Service 5 = Express 30, no buffers, offered by provider 1.
	base := spTime(5, 9)
	if _, err := f.svc.Create(ctx, input(1, 1, 5, base, "base")); err != nil {
		t.Fatalf("base booking: %v", err)
	}
	// 09:30 is adjacent and must be accepted.
	if _, err := f.svc.Create(ctx, input(1, 1, 5, base.Add(30*time.Minute), "adjacent")); err != nil {
		t.Errorf("adjacent booking should be accepted: %v", err)
	}
	// Any start inside (09:00, 10:00) must be rejected.
	for _, off := range []time.Duration{1 * time.Minute, 15 * time.Minute, 29 * time.Minute} {
		if _, err := f.svc.Create(ctx, input(1, 1, 5, base.Add(off), "overlap-"+off.String())); !errors.Is(err, ErrConflict) {
			t.Errorf("offset %v: expected conflict, got %v", off, err)
		}
	}
	checkInvariants(t, f)
}

// TestR2CancelVersusBook races a cancellation against new bookings for the same slot.
func TestR2CancelVersusBook(t *testing.T) {
	f := requireR2(t)
	ctx := context.Background()
	for round := 0; round < 6; round++ {
		f.reset(t)
		cancelFirst := round%2 == 0
		start := spTime(6, 9)
		res, err := f.svc.Create(ctx, input(1, 1, 5, start, "original"))
		if err != nil {
			t.Fatalf("original: %v", err)
		}
		var wg sync.WaitGroup
		wg.Add(1)
		var cancelErr error
		bookErrs := make([]error, 10)
		launchCancel := func() {
			go func() {
				defer wg.Done()
				_, cancelErr = f.svc.Cancel(ctx, Actor{Principal: f.admin, OrgID: 1}, res.Booking.ID, "race")
			}()
		}
		launchBooks := func() {
			for i := 0; i < 10; i++ {
				wg.Add(1)
				go func(i int) {
					defer wg.Done()
					_, bookErrs[i] = f.svc.Create(ctx, input(1, 1, 5, start, fmt.Sprintf("race-book-%d-%d", round, i)))
				}(i)
			}
		}
		if cancelFirst {
			launchCancel()
			time.Sleep(20 * time.Millisecond)
			launchBooks()
		} else {
			launchBooks()
			time.Sleep(20 * time.Millisecond)
			launchCancel()
		}
		wg.Wait()
		if cancelErr != nil {
			t.Errorf("round %d: cancel failed: %v", round, cancelErr)
		}
		accepted := 0
		for _, e := range bookErrs {
			if e == nil {
				accepted++
			} else if !errors.Is(e, ErrConflict) {
				t.Errorf("round %d: unexpected booking error: %v", round, e)
			}
		}
		var status string
		if err := f.owner.QueryRow(ctx, `SELECT status FROM booking WHERE id=$1`, res.Booking.ID).Scan(&status); err != nil {
			t.Fatal(err)
		}
		var active int64
		if err := f.owner.QueryRow(ctx, `SELECT count(*) FROM occupancy WHERE released_at IS NULL`).Scan(&active); err != nil {
			t.Fatal(err)
		}
		t.Logf("round=%d cancel_first=%v cancel_status=%s accepted_new=%d active_occupancy=%d", round, cancelFirst, status, accepted, active)
		if status != "cancelled" {
			t.Errorf("round %d: original was not cancelled", round)
		}
		if accepted > 1 {
			t.Errorf("round %d: %d bookings accepted for one slot", round, accepted)
		}
		if cancelFirst && accepted != 1 {
			t.Errorf("round %d: after a completed cancellation exactly one new booking should win, got %d", round, accepted)
		}
		if active != int64(accepted) {
			t.Errorf("round %d: active occupancy %d != accepted %d", round, active, accepted)
		}
		checkInvariants(t, f)
	}
}

// TestR2ReschedulePreservesOriginal verifies that losing reschedules leave the
// original bookings intact.
func TestR2ReschedulePreservesOriginal(t *testing.T) {
	f := requireR2(t)
	ctx := context.Background()
	for round := 0; round < 5; round++ {
		f.reset(t)
		a, err := f.svc.Create(ctx, input(1, 1, 5, spTime(7, 9), "A"))
		if err != nil {
			t.Fatal(err)
		}
		b, err := f.svc.Create(ctx, input(1, 1, 5, spTime(7, 11), "B"))
		if err != nil {
			t.Fatal(err)
		}
		var wg sync.WaitGroup
		wg.Add(2)
		var errA, errB error
		go func() {
			defer wg.Done()
			_, errA = f.svc.Reschedule(ctx, Actor{Principal: f.admin, OrgID: 1}, a.Booking.ID, spTime(7, 11), "A->B slot")
		}()
		go func() {
			defer wg.Done()
			_, errB = f.svc.Reschedule(ctx, Actor{Principal: f.admin, OrgID: 1}, b.Booking.ID, spTime(7, 9), "B->A slot")
		}()
		wg.Wait()
		var startA, startB string
		if err := f.owner.QueryRow(ctx, `SELECT to_char(start_at AT TIME ZONE 'UTC','YYYY-MM-DD HH24:MI') FROM booking WHERE id=$1`, a.Booking.ID).Scan(&startA); err != nil {
			t.Fatal(err)
		}
		if err := f.owner.QueryRow(ctx, `SELECT to_char(start_at AT TIME ZONE 'UTC','YYYY-MM-DD HH24:MI') FROM booking WHERE id=$1`, b.Booking.ID).Scan(&startB); err != nil {
			t.Fatal(err)
		}
		t.Logf("round=%d A=%s B=%s errA=%v errB=%v", round, startA, startB, errA, errB)
		if errA == nil || errB == nil {
			t.Logf("round=%d: at least one swap attempt succeeded (not necessarily wrong)", round)
		}
		if startA != "2027-01-07 12:00" || startB != "2027-01-07 14:00" {
			t.Errorf("round %d: original bookings were not preserved: A=%s B=%s", round, startA, startB)
		}
		checkInvariants(t, f)
	}
}

// TestR2PublicAvailabilityContract checks provider timezone labelling and that
// an unbookable provider/service pair is not advertised.
func TestR2PublicAvailabilityContract(t *testing.T) {
	f := requireDB(t)
	ctx := context.Background()
	day := time.Date(2027, 1, 4, 0, 0, 0, 0, time.UTC)
	// Provider 3 is America/New_York while the organization is America/Sao_Paulo.
	_, tz, err := f.svc.Availability(ctx, 1, 3, 3, day, day)
	if err != nil {
		t.Fatalf("availability: %v", err)
	}
	if tz != "America/New_York" {
		t.Errorf("expected provider timezone America/New_York, got %q", tz)
	}
	// Service 5 is not offered by provider 2.
	if _, _, err := f.svc.Availability(ctx, 1, 2, 5, day, day); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound for an unassigned pair, got %v", err)
	}
}

// TestR2CreateProfessionalRejectsForeignUser verifies the organization check on
// linking a team account to a professional.
func TestR2CreateProfessionalRejectsForeignUser(t *testing.T) {
	f := requireDB(t)
	foreign := int64(4) // admin2 belongs to organization 2
	if _, err := f.svc.CreateProfessional(context.Background(), f.admin, "Intrusa", "UTC", &foreign); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

// requireDB runs a test against PostgreSQL when the test DSNs are configured.
func requireDB(t *testing.T) *fixture {
	t.Helper()
	if os.Getenv("TEST_DATABASE_URL") == "" || os.Getenv("TEST_MIGRATION_URL") == "" {
		t.Skip("TEST_DATABASE_URL and TEST_MIGRATION_URL are required (PostgreSQL)")
	}
	return setupScheduling(t)
}

// TestR2GlobalBlockVersusBook races an organization-wide block against bookings.
func TestR2GlobalBlockVersusBook(t *testing.T) {
	f := requireR2(t)
	ctx := context.Background()
	for round := 0; round < 6; round++ {
		f.reset(t)
		blockFirst := round%2 == 0
		start := spTime(8, 9)
		end := start.Add(30 * time.Minute)
		var wg sync.WaitGroup
		wg.Add(1)
		var blockErr error
		var blocked int
		bookErrs := make([]error, 10)
		launchBlock := func() {
			go func() {
				defer wg.Done()
				blocked, blockErr = f.svc.CreateGlobalBlock(ctx, f.admin, start, end, "race")
			}()
		}
		launchBooks := func() {
			for i := 0; i < 10; i++ {
				wg.Add(1)
				go func(i int) {
					defer wg.Done()
					_, bookErrs[i] = f.svc.Create(ctx, input(1, 1, 5, start, fmt.Sprintf("vs-block-%d-%d", round, i)))
				}(i)
			}
		}
		if blockFirst {
			launchBlock()
			time.Sleep(20 * time.Millisecond)
			launchBooks()
		} else {
			launchBooks()
			time.Sleep(20 * time.Millisecond)
			launchBlock()
		}
		wg.Wait()
		accepted := 0
		for _, e := range bookErrs {
			if e == nil {
				accepted++
			}
		}
		blockOK := blockErr == nil
		t.Logf("round=%d block_first=%v block_ok=%v blocked=%d bookings_accepted=%d block_err=%v", round, blockFirst, blockOK, blocked, accepted, blockErr)
		if blockOK && accepted > 0 {
			t.Errorf("round %d: block committed but %d bookings were accepted in the same interval", round, accepted)
		}
		if !blockOK && accepted == 0 {
			t.Errorf("round %d: block failed but no booking won: %v", round, blockErr)
		}
		if blockFirst && !blockOK {
			t.Errorf("round %d: block launched first should have won: %v", round, blockErr)
		}
		checkInvariants(t, f)
	}
}
