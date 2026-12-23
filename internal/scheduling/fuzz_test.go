package scheduling

import (
	"testing"
	"time"
)

// FuzzIntervalAlgebra checks Subtract's contract on arbitrary intervals:
// results stay inside a window, never intersect busy time, and never exceed
// the total window duration.
func FuzzIntervalAlgebra(f *testing.F) {
	f.Add(int64(0), int64(60), int64(30), int64(90))
	f.Add(int64(120), int64(30), int64(0), int64(240))

	f.Fuzz(func(t *testing.T, a, b, c, d int64) {
		base := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
		norm := func(v int64) (time.Time, time.Time) {
			if v < 0 {
				v = -v
			}
			start := base.Add(time.Duration(v%1440) * time.Minute)
			end := start.Add(time.Duration(v/1440%1440+1) * time.Minute)
			return start, end
		}
		w1s, w1e := norm(a)
		w2s, w2e := norm(b)
		bs, be := norm(c)
		_ = d

		windows := []Interval{{Start: w1s, End: w1e}, {Start: w2s, End: w2e}}
		busy := []Interval{{Start: bs, End: be}}
		out := Subtract(windows, busy)
		union := Merge(windows)

		var totalWindow, totalOut time.Duration
		for _, w := range windows {
			totalWindow += w.Duration()
		}
		for _, iv := range out {
			if !iv.End.After(iv.Start) {
				t.Fatalf("non-positive result interval: %+v", iv)
			}
			totalOut += iv.Duration()
			if iv.Intersects(busy[0]) {
				t.Fatalf("result intersects busy: result=%+v busy=%+v", iv, busy[0])
			}
			inside := false
			for _, w := range union {
				if !iv.Start.Before(w.Start) && !iv.End.After(w.End) {
					inside = true
				}
			}
			if !inside {
				t.Fatalf("result outside the merged windows: result=%+v union=%+v", iv, union)
			}
		}
		if totalOut > totalWindow {
			t.Fatalf("output longer than input: out=%v window=%v", totalOut, totalWindow)
		}
	})
}

// FuzzResolveWall checks that every resolved instant really denotes the
// requested wall time and that a wall time has at most two occurrences.
func FuzzResolveWall(f *testing.F) {
	f.Add(int64(2), int64(30))
	f.Add(int64(14), int64(0))
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		f.Fatalf("tzdata: %v", err)
	}
	f.Fuzz(func(t *testing.T, hour, minute int64) {
		if hour < 0 {
			hour = -hour
		}
		if minute < 0 {
			minute = -minute
		}
		w := time.Date(2027, 3, 14, int(hour%24), int(minute%60), 0, 0, time.UTC)
		got := ResolveWall(w, loc)
		if len(got) > 2 {
			t.Fatalf("%v resolved to %d instants", w, len(got))
		}
		for _, inst := range got {
			if !WallOf(inst, loc).Equal(w) {
				t.Fatalf("roundtrip: wall=%v got=%v", w, WallOf(inst, loc))
			}
		}
	})
}
