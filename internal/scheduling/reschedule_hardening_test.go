package scheduling

// AH-GOV-002A: reschedule idempotency, recovery and limit.

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

func createForReschedule(t *testing.T, f *fixture, start time.Time, key string) *CreateResult {
	t.Helper()
	return mustCreate(t, f, input(1, 1, 5, start, key))
}

// TestRescheduleLostResponseRecovery reproduces the R2 defect: the DB committed
// but the response (with the rotated token) was lost.
func TestRescheduleLostResponseRecovery(t *testing.T) {
	f := requireDB(t)
	ctx := context.Background()
	created := createForReschedule(t, f, spTime(5, 9), "create-a")
	first := spTime(5, 10)

	res, err := f.svc.Reschedule(ctx, Actor{TokenRaw: created.ManageToken, OrgID: 1, IdempotencyKey: "resched-key"}, created.Booking.ID, first, "primeiro")
	if err != nil {
		t.Fatalf("first reschedule: %v", err)
	}
	if res.ManageToken == "" || res.ManageToken == created.ManageToken {
		t.Fatalf("expected a rotated token, got %+v", res)
	}
	lostToken := res.ManageToken // response lost: client never sees it

	// Legitimate retry with the same token + key must recover the operation.
	// A fresh Service instance simulates a process restart: no in-memory state.
	fresh := &Service{DB: f.svc.DB, Engine: NewEngine(), Now: f.svc.Now}
	retry, err := fresh.Reschedule(ctx, Actor{TokenRaw: created.ManageToken, OrgID: 1, IdempotencyKey: "resched-key"}, created.Booking.ID, first, "primeiro")
	if err != nil {
		t.Fatalf("retry after lost response must recover, got %v", err)
	}
	if retry.ManageToken == "" {
		t.Fatal("recovery must issue a usable token")
	}
	if !retry.Replayed {
		t.Error("recovery should be marked as replayed")
	}
	if _, err := f.svc.GetByToken(ctx, 1, retry.ManageToken); err != nil {
		t.Fatalf("recovered token must be usable: %v", err)
	}
	if _, err := f.svc.GetByToken(ctx, 1, lostToken); !errors.Is(err, ErrInvalidToken) {
		t.Errorf("the unreachable token must have been revoked, got %v", err)
	}

	// The same key with a different payload is rejected.
	if _, err := f.svc.Reschedule(ctx, Actor{TokenRaw: created.ManageToken, OrgID: 1, IdempotencyKey: "resched-key"}, created.Booking.ID, spTime(5, 11), "outro"); !errors.Is(err, ErrIdempotencyReuse) {
		t.Errorf("same key with a different payload: expected ErrIdempotencyReuse, got %v", err)
	}
	// A different key cannot reuse the revoked token.
	if _, err := f.svc.Reschedule(ctx, Actor{TokenRaw: created.ManageToken, OrgID: 1, IdempotencyKey: "other-key"}, created.Booking.ID, spTime(5, 11), "outro"); !errors.Is(err, ErrInvalidToken) {
		t.Errorf("revoked token with a new key: expected ErrInvalidToken, got %v", err)
	}
	// The counter was incremented exactly once.
	var count int
	if err := f.owner.QueryRow(ctx, `SELECT reschedule_count FROM booking WHERE id=$1`, created.Booking.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Errorf("reschedule_count = %d, want 1", count)
	}
}

// TestRescheduleLimit verifies the recovered policy (default 1) transactionally.
func TestRescheduleLimit(t *testing.T) {
	f := requireDB(t)
	ctx := context.Background()
	created := createForReschedule(t, f, spTime(6, 9), "create-b")

	res, err := f.svc.Reschedule(ctx, Actor{TokenRaw: created.ManageToken, OrgID: 1, IdempotencyKey: "lim-1"}, created.Booking.ID, spTime(6, 10), "")
	if err != nil {
		t.Fatalf("first reschedule must be allowed: %v", err)
	}
	// Second reschedule exceeds the default limit of 1.
	if _, err := f.svc.Reschedule(ctx, Actor{TokenRaw: res.ManageToken, OrgID: 1, IdempotencyKey: "lim-2"}, created.Booking.ID, spTime(6, 11), ""); !errors.Is(err, ErrRescheduleLimit) {
		t.Fatalf("expected ErrRescheduleLimit, got %v", err)
	}
	var count int
	if err := f.owner.QueryRow(ctx, `SELECT reschedule_count FROM booking WHERE id=$1`, created.Booking.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Errorf("rejected attempt must not consume the limit: count=%d", count)
	}
	// Raising the configuration allows the next one (read at operation time).
	if _, err := f.owner.Exec(ctx, `UPDATE organization SET reschedule_limit=2 WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	// An invalid attempt (outside the working window) is rolled back and does
	// not consume the limit.
	if _, err := f.svc.Reschedule(ctx, Actor{TokenRaw: res.ManageToken, OrgID: 1, IdempotencyKey: "lim-invalid"}, created.Booking.ID, spTime(6, 7), ""); !errors.Is(err, ErrConflict) {
		t.Fatalf("expected conflict for an unavailable slot, got %v", err)
	}
	if err := f.owner.QueryRow(ctx, `SELECT reschedule_count FROM booking WHERE id=$1`, created.Booking.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Errorf("invalid attempt must not consume the limit: count=%d", count)
	}
	res2, err := f.svc.Reschedule(ctx, Actor{TokenRaw: res.ManageToken, OrgID: 1, IdempotencyKey: "lim-2"}, created.Booking.ID, spTime(6, 11), "")
	if err != nil {
		t.Fatalf("second reschedule with limit 2: %v", err)
	}
	// Cancellation does not reset the counter, and a cancelled booking cannot
	// be rescheduled.
	if _, err := f.svc.Cancel(ctx, Actor{Principal: f.admin, OrgID: 1}, created.Booking.ID, "teste"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Reschedule(ctx, Actor{TokenRaw: res2.ManageToken, OrgID: 1, IdempotencyKey: "lim-after-cancel"}, created.Booking.ID, spTime(6, 12), ""); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("reschedule after cancel: expected ErrInvalidInput, got %v", err)
	}
	if err := f.owner.QueryRow(ctx, `SELECT reschedule_count FROM booking WHERE id=$1`, created.Booking.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Errorf("count after cancel = %d, want 2", count)
	}
	// Zero disallows every reschedule for a new booking.
	created2 := createForReschedule(t, f, spTime(6, 14), "create-c")
	if _, err := f.owner.Exec(ctx, `UPDATE organization SET reschedule_limit=0 WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Reschedule(ctx, Actor{TokenRaw: created2.ManageToken, OrgID: 1, IdempotencyKey: "lim-0"}, created2.Booking.ID, spTime(6, 15), ""); !errors.Is(err, ErrRescheduleLimit) {
		t.Errorf("limit 0: expected ErrRescheduleLimit, got %v", err)
	}
}

// TestRescheduleTokenScoping verifies tokens cannot cross bookings or orgs.
func TestRescheduleTokenScoping(t *testing.T) {
	f := requireDB(t)
	ctx := context.Background()
	a := createForReschedule(t, f, spTime(7, 9), "sc-a")
	b := createForReschedule(t, f, spTime(7, 11), "sc-b")

	if _, err := f.svc.Reschedule(ctx, Actor{TokenRaw: b.ManageToken, OrgID: 1, IdempotencyKey: "sc-key"}, a.Booking.ID, spTime(7, 10), ""); !errors.Is(err, ErrInvalidToken) && !errors.Is(err, ErrIdempotencyReuse) {
		t.Errorf("token of another booking: expected rejection, got %v", err)
	}
	if _, err := f.svc.Reschedule(ctx, Actor{TokenRaw: a.ManageToken, OrgID: 2, IdempotencyKey: "sc-key-2"}, a.Booking.ID, spTime(7, 10), ""); !errors.Is(err, ErrNotFound) {
		t.Errorf("token of another organization: expected ErrNotFound, got %v", err)
	}
	if _, err := f.svc.Reschedule(ctx, Actor{TokenRaw: "not-a-token", OrgID: 1, IdempotencyKey: "sc-key-3"}, a.Booking.ID, spTime(7, 10), ""); !errors.Is(err, ErrInvalidToken) {
		t.Errorf("invalid token: expected ErrInvalidToken, got %v", err)
	}
	// Expired token.
	if _, err := f.owner.Exec(ctx, `UPDATE booking_token SET expires_at=now()-interval '1 hour' WHERE booking_id=$1`, b.Booking.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Reschedule(ctx, Actor{TokenRaw: b.ManageToken, OrgID: 1, IdempotencyKey: "sc-key-4"}, b.Booking.ID, spTime(7, 10), ""); !errors.Is(err, ErrInvalidToken) {
		t.Errorf("expired token: expected ErrInvalidToken, got %v", err)
	}
}

// TestRescheduleConcurrentSameKey verifies the unique index serializes retries.
func TestRescheduleConcurrentSameKey(t *testing.T) {
	f := requireDB(t)
	ctx := context.Background()
	created := createForReschedule(t, f, spTime(8, 9), "cc-create")
	const n = 20
	var wg sync.WaitGroup
	errs := make([]error, n)
	tokens := make([]string, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			res, err := f.svc.Reschedule(ctx, Actor{TokenRaw: created.ManageToken, OrgID: 1, IdempotencyKey: "cc-key"}, created.Booking.ID, spTime(8, 10), "")
			errs[i] = err
			if res != nil {
				tokens[i] = res.ManageToken
			}
		}(i)
	}
	wg.Wait()
	var ok, rejected int
	for _, err := range errs {
		switch {
		case err == nil:
			ok++
		case errors.Is(err, ErrIdempotencyReuse), errors.Is(err, ErrInvalidToken):
			rejected++
		default:
			t.Errorf("unexpected error: %v", err)
		}
	}
	t.Logf("same-key concurrent: ok=%d rejected=%d", ok, rejected)
	if ok < 1 {
		t.Fatal("at least one request must complete")
	}
	var count int
	if err := f.owner.QueryRow(ctx, `SELECT reschedule_count FROM booking WHERE id=$1`, created.Booking.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Errorf("exactly one reschedule must be counted, got %d", count)
	}
	checkInvariants(t, f)
}

// TestRescheduleConcurrentDistinctKeys verifies the limit holds under races.
func TestRescheduleConcurrentDistinctKeys(t *testing.T) {
	f := requireDB(t)
	ctx := context.Background()
	created := createForReschedule(t, f, spTime(9, 9), "dk-create")
	const n = 10
	var wg sync.WaitGroup
	errs := make([]error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, errs[i] = f.svc.Reschedule(ctx, Actor{TokenRaw: created.ManageToken, OrgID: 1, IdempotencyKey: "dk-" + string(rune('a'+i))}, created.Booking.ID, spTime(9, 10+2*i), "")
		}(i)
	}
	wg.Wait()
	ok, limited := 0, 0
	for _, err := range errs {
		switch {
		case err == nil:
			ok++
		case errors.Is(err, ErrRescheduleLimit), errors.Is(err, ErrInvalidToken), errors.Is(err, ErrConflict):
			limited++
		default:
			t.Errorf("unexpected: %v", err)
		}
	}
	t.Logf("distinct-key concurrent: ok=%d rejected=%d", ok, limited)
	if ok != 1 {
		t.Errorf("with limit 1 exactly one reschedule must succeed, got %d", ok)
	}
	var count int
	if err := f.owner.QueryRow(ctx, `SELECT reschedule_count FROM booking WHERE id=$1`, created.Booking.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Errorf("count = %d, want 1", count)
	}
	checkInvariants(t, f)
}

// TestRescheduleAdminBypassesLimitAndIsIdempotent verifies staff behavior.
func TestRescheduleAdminBypassesLimitAndIsIdempotent(t *testing.T) {
	f := requireDB(t)
	ctx := context.Background()
	created := createForReschedule(t, f, spTime(10, 9), "adm-create")
	if _, err := f.owner.Exec(ctx, `UPDATE organization SET reschedule_limit=0 WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	actor := Actor{Principal: f.admin, OrgID: 1, IdempotencyKey: "adm-key"}
	if _, err := f.svc.Reschedule(ctx, actor, created.Booking.ID, spTime(10, 10), "admin move"); err != nil {
		t.Fatalf("admin reschedule must bypass the customer limit: %v", err)
	}
	res, err := f.svc.Reschedule(ctx, actor, created.Booking.ID, spTime(10, 10), "admin move")
	if err != nil {
		t.Fatalf("admin replay: %v", err)
	}
	if !res.Replayed {
		t.Error("admin replay should be marked")
	}
	var count int
	if err := f.owner.QueryRow(ctx, `SELECT reschedule_count FROM booking WHERE id=$1`, created.Booking.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Errorf("admin moves must not consume the customer limit, count=%d", count)
	}
}

// TestCountActiveBookingsTenantContext is the regression for the R2 fix that
// added the missing RLS context.
func TestCountActiveBookingsTenantContext(t *testing.T) {
	f := requireDB(t)
	ctx := context.Background()
	createForReschedule(t, f, spTime(11, 9), "count-create")
	n, err := f.svc.CountActiveBookings(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("org 1 active bookings = %d, want 1", n)
	}
	n2, err := f.svc.CountActiveBookings(ctx, 2)
	if err != nil {
		t.Fatal(err)
	}
	if n2 != 0 {
		t.Fatalf("org 2 active bookings = %d, want 0 (isolation)", n2)
	}
}
