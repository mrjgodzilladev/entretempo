package scheduling

// AH-GOV-004: shared resources across providers.

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestAH4SharedResourceConcurrency(t *testing.T) {
	f := requireDB(t)
	ctx := context.Background()
	room, err := f.svc.CreateResource(ctx, f.admin, "Sala 1", "room")
	if err != nil {
		t.Fatalf("create resource: %v", err)
	}
	if err := f.svc.AssignServiceResource(ctx, f.admin, 1, room.ID); err != nil {
		t.Fatalf("assign: %v", err)
	}

	start := spTime(5, 9)
	var wg sync.WaitGroup
	errs := make([]error, 2)
	providers := []int64{1, 2}
	for i := range errs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, errs[i] = f.svc.Create(ctx, input(1, providers[i], 1, start, fmt.Sprintf("ah4-res-%d", i)))
		}(i)
	}
	wg.Wait()

	accepted, conflicts := 0, 0
	for _, err := range errs {
		switch {
		case err == nil:
			accepted++
		case errors.Is(err, ErrConflict):
			conflicts++
		default:
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if accepted != 1 || conflicts != 1 {
		t.Fatalf("accepted=%d conflicts=%d, want 1/1", accepted, conflicts)
	}

	var bookings, activeResource int
	if err := f.owner.QueryRow(ctx, `SELECT count(*) FROM booking WHERE start_at=$1 AND status='confirmed'`, start).Scan(&bookings); err != nil {
		t.Fatal(err)
	}
	if err := f.owner.QueryRow(ctx, `SELECT count(*) FROM resource_occupancy WHERE resource_id=$1 AND released_at IS NULL`, room.ID).Scan(&activeResource); err != nil {
		t.Fatal(err)
	}
	if bookings != 1 || activeResource != 1 {
		t.Fatalf("bookings=%d resource_occupancy=%d, want 1/1", bookings, activeResource)
	}

	// The losing provider no longer offers that start.
	var winningProvider int64
	if err := f.owner.QueryRow(ctx, `SELECT provider_id FROM booking WHERE start_at=$1`, start).Scan(&winningProvider); err != nil {
		t.Fatal(err)
	}
	other := int64(1)
	if winningProvider == 1 {
		other = 2
	}
	day := time.Date(2027, 1, 5, 0, 0, 0, 0, time.UTC)
	slots, _, err := f.svc.Availability(ctx, 1, other, 1, day, day)
	if err != nil {
		t.Fatal(err)
	}
	for _, sl := range slots {
		if sl.Start.Equal(start) {
			t.Fatalf("provider %d still offers %v while the room is busy", other, start)
		}
	}
}

func TestAH4ResourceReleaseAndReschedule(t *testing.T) {
	f := requireDB(t)
	ctx := context.Background()
	room, err := f.svc.CreateResource(ctx, f.admin, "Projetor", "equipment")
	if err != nil {
		t.Fatal(err)
	}
	if err := f.svc.AssignServiceResource(ctx, f.admin, 1, room.ID); err != nil {
		t.Fatal(err)
	}
	first := mustCreate(t, f, input(1, 1, 1, spTime(6, 9), "ah4-first"))
	second := mustCreate(t, f, input(1, 2, 1, spTime(6, 11), "ah4-second"))

	actor := Actor{Principal: f.admin, OrgID: 1}
	if _, err := f.svc.Reschedule(ctx, actor, second.Booking.ID, spTime(6, 9), "conflito de sala"); !errors.Is(err, ErrConflict) {
		t.Fatalf("reschedule into a busy resource: %v", err)
	}
	b, err := f.svc.GetBooking(ctx, f.admin, second.Booking.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !b.StartAt.Equal(spTime(6, 11)) {
		t.Fatalf("original moved on conflict: %v", b.StartAt)
	}

	if _, err := f.svc.Cancel(ctx, actor, first.Booking.ID, "libera sala"); err != nil {
		t.Fatal(err)
	}
	day := time.Date(2027, 1, 6, 0, 0, 0, 0, time.UTC)
	slots, _, err := f.svc.Availability(ctx, 1, 2, 1, day, day)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, sl := range slots {
		if sl.Start.Equal(spTime(6, 9)) {
			found = true
		}
	}
	if !found {
		t.Fatal("cancelling the booking did not release the resource slot")
	}
}

func TestAH4ResourceTenantIsolation(t *testing.T) {
	f := requireDB(t)
	ctx := context.Background()
	roomA, err := f.svc.CreateResource(ctx, f.admin, "Sala A", "room")
	if err != nil {
		t.Fatal(err)
	}
	roomB, err := f.svc.CreateResource(ctx, f.admin2, "Sala B", "room")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.CreateResource(ctx, f.admin, "Sala A", "room"); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("duplicate name: %v", err)
	}
	if err := f.svc.AssignServiceResource(ctx, f.admin, 1, roomB.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-organization assignment: %v", err)
	}
	if _, err := f.owner.Exec(ctx,
		`INSERT INTO service_resource(organization_id,service_id,resource_id) VALUES (1,1,$1)`, roomB.ID); err == nil {
		t.Fatal("cross-organization service_resource was accepted")
	}

	listA, err := f.svc.ListResources(ctx, f.admin)
	if err != nil || len(listA) != 1 || listA[0].ID != roomA.ID {
		t.Fatalf("org A resources: %+v err=%v", listA, err)
	}
	listB, err := f.svc.ListResources(ctx, f.admin2)
	if err != nil || len(listB) != 1 || listB[0].ID != roomB.ID {
		t.Fatalf("org B resources: %+v err=%v", listB, err)
	}
}

func TestAH4ResourceOccupancyConstraint(t *testing.T) {
	f := requireDB(t)
	ctx := context.Background()
	room, err := f.svc.CreateResource(ctx, f.admin, "Consultório", "room")
	if err != nil {
		t.Fatal(err)
	}
	if err := f.svc.AssignServiceResource(ctx, f.admin, 1, room.ID); err != nil {
		t.Fatal(err)
	}
	first := mustCreate(t, f, input(1, 1, 1, spTime(7, 9), "ah4-occ-first"))
	_ = first
	// Service 2 does not require the room, so this booking has no resource row.
	second := mustCreate(t, f, input(1, 1, 2, spTime(7, 12), "ah4-occ-second"))

	// Direct overlapping insert must be rejected by the exclusion constraint.
	if _, err := f.owner.Exec(ctx, `
		INSERT INTO resource_occupancy(organization_id, resource_id, during, booking_id)
		VALUES (1,$1,tstzrange('2027-01-07T09:30:00-03','2027-01-07T10:15:00-03','[)'),$2)`,
		room.ID, second.Booking.ID); err == nil {
		t.Fatal("overlapping resource occupancy was accepted")
	} else {
		expectSQLState(t, err, "23P01")
	}
}
