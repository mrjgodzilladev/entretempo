package scheduling

import (
	"math/rand"
	"testing"
	"time"
)

func mustLoc(t *testing.T, name string) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation(name)
	if err != nil {
		t.Fatalf("LoadLocation(%s): %v", name, err)
	}
	return loc
}

func TestResolveWallGap(t *testing.T) {
	ny := mustLoc(t, "America/New_York")
	if got := ResolveWall(naive(2026, 3, 8, 2, 30), ny); len(got) != 0 {
		t.Fatalf("gap should have no instant, got %v", got)
	}
}

func TestResolveWallFold(t *testing.T) {
	ny := mustLoc(t, "America/New_York")
	got := ResolveWall(naive(2026, 11, 1, 1, 30), ny)
	if len(got) != 2 {
		t.Fatalf("fold should have two instants, got %v", got)
	}
	if !got[0].Before(got[1]) {
		t.Fatalf("instants not sorted: %v", got)
	}
	if got[0].Sub(got[1]) != -time.Hour {
		t.Fatalf("expected one hour difference, got %v", got[1].Sub(got[0]))
	}
}

func TestResolveWallNormalAndFractional(t *testing.T) {
	cases := []struct {
		zone string
		w    time.Time
	}{
		{"America/Sao_Paulo", naive(2026, 3, 8, 2, 30)},
		{"Asia/Kathmandu", naive(2026, 6, 1, 12, 0)},
		{"Australia/Eucla", naive(2026, 6, 1, 12, 0)},
		{"America/St_Johns", naive(2026, 6, 1, 12, 0)},
	}
	for _, c := range cases {
		loc := mustLoc(t, c.zone)
		got := ResolveWall(c.w, loc)
		if len(got) != 1 {
			t.Fatalf("%s %v: expected one instant, got %v", c.zone, c.w, got)
		}
		if !WallOf(got[0], loc).Equal(c.w) {
			t.Fatalf("%s: roundtrip failed %v -> %v", c.zone, c.w, WallOf(got[0], loc))
		}
	}
}

func TestWindowIntervalSpringForward(t *testing.T) {
	ny := mustLoc(t, "America/New_York")
	iv, ok := WindowInterval(naive(2026, 3, 8, 1, 0), naive(2026, 3, 8, 4, 0), ny)
	if !ok {
		t.Fatal("window should exist")
	}
	if got := iv.Duration(); got != 2*time.Hour {
		t.Fatalf("spring window should be 2h absolute, got %v", got)
	}
}

func TestWindowIntervalFallBack(t *testing.T) {
	ny := mustLoc(t, "America/New_York")
	iv, ok := WindowInterval(naive(2026, 11, 1, 1, 0), naive(2026, 11, 1, 3, 0), ny)
	if !ok {
		t.Fatal("window should exist")
	}
	if got := iv.Duration(); got != 3*time.Hour {
		t.Fatalf("fall window should be 3h absolute, got %v", got)
	}
}

func TestSubtractAndAdjacency(t *testing.T) {
	a := Interval{Start: time.Date(2026, 5, 1, 9, 0, 0, 0, time.UTC), End: time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC)}
	b := Interval{Start: a.End, End: a.End.Add(time.Hour)}
	if a.Intersects(b) {
		t.Fatal("adjacent intervals must not intersect")
	}
	free := Subtract([]Interval{a}, []Interval{{Start: a.Start.Add(15 * time.Minute), End: a.Start.Add(45 * time.Minute)}})
	if len(free) != 2 {
		t.Fatalf("expected two remaining segments, got %v", free)
	}
	if free[0].End.Sub(free[0].Start) != 15*time.Minute || free[1].End.Sub(free[1].Start) != 15*time.Minute {
		t.Fatalf("unexpected segments: %v", free)
	}
}

// TestIntervalProperties checks Merge/Subtract invariants over deterministic
// pseudo-random inputs: outputs stay inside the windows, never touch busy time,
// never overlap each other, and subtracting twice changes nothing.
func TestIntervalProperties(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	base := time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)
	randomSet := func(n int) []Interval {
		var out []Interval
		for i := 0; i < n; i++ {
			start := base.Add(time.Duration(rng.Intn(48)) * 30 * time.Minute)
			length := time.Duration(rng.Intn(6)+1) * 30 * time.Minute
			out = append(out, Interval{Start: start, End: start.Add(length)})
		}
		return out
	}
	total := func(set []Interval) time.Duration {
		var d time.Duration
		for _, iv := range set {
			d += iv.Duration()
		}
		return d
	}
	for iter := 0; iter < 500; iter++ {
		windows := randomSet(rng.Intn(5) + 1)
		busy := randomSet(rng.Intn(5))
		out := Subtract(windows, busy)
		mergedWindows := Merge(windows)
		for i, iv := range out {
			if !iv.End.After(iv.Start) {
				t.Fatalf("iter %d: empty/negative output %v", iter, iv)
			}
			inside := false
			for _, w := range mergedWindows {
				if !iv.Start.Before(w.Start) && !iv.End.After(w.End) {
					inside = true
					break
				}
			}
			if !inside {
				t.Fatalf("iter %d: output %v outside windows", iter, iv)
			}
			for _, b := range busy {
				if iv.Intersects(b) {
					t.Fatalf("iter %d: output %v intersects busy %v", iter, iv, b)
				}
			}
			for j := i + 1; j < len(out); j++ {
				if iv.Intersects(out[j]) {
					t.Fatalf("iter %d: outputs overlap: %v %v", iter, iv, out[j])
				}
			}
		}
		if total(out) > total(mergedWindows) {
			t.Fatalf("iter %d: subtract grew the window set", iter)
		}
		if again := Subtract(out, busy); total(again) != total(out) {
			t.Fatalf("iter %d: subtract is not stable: %v vs %v", iter, total(out), total(again))
		}
	}
}
