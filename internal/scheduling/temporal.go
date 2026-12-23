// Package scheduling owns availability, bookings, blocks and the occupancy ledger.
package scheduling

import (
	"sort"
	"time"
)

// Interval is a half-open [Start, End) absolute interval.
type Interval struct {
	Start time.Time
	End   time.Time
}

// Duration returns End - Start.
func (i Interval) Duration() time.Duration { return i.End.Sub(i.Start) }

// Intersects reports half-open overlap. Adjacent intervals do not intersect.
func (i Interval) Intersects(o Interval) bool {
	return i.Start.Before(o.End) && o.Start.Before(i.End)
}

// WallOf returns the wall-clock reading of t in loc, encoded as UTC.
func WallOf(t time.Time, loc *time.Location) time.Time {
	lt := t.In(loc)
	return time.Date(lt.Year(), lt.Month(), lt.Day(), lt.Hour(), lt.Minute(), lt.Second(), 0, time.UTC)
}

func naive(y int, m time.Month, d, hh, mm int) time.Time {
	return time.Date(y, m, d, hh, mm, 0, 0, time.UTC)
}

// ResolveWall maps a wall time to every real instant it denotes.
// Zero results = gap; two results = fold; one = normal.
func ResolveWall(w time.Time, loc *time.Location) []time.Time {
	y, m, d := w.Date()
	hh, mm, ss := w.Clock()
	base := time.Date(y, m, d, hh, mm, ss, 0, loc)

	var offsets []int
	for _, probe := range []time.Duration{-36 * time.Hour, 0, 36 * time.Hour} {
		_, off := base.Add(probe).Zone()
		found := false
		for _, o := range offsets {
			if o == off {
				found = true
			}
		}
		if !found {
			offsets = append(offsets, off)
		}
	}

	var out []time.Time
	for _, off := range offsets {
		candidate := w.Add(-time.Duration(off) * time.Second).In(loc)
		if !WallOf(candidate, loc).Equal(w) {
			continue
		}
		dup := false
		for _, existing := range out {
			if existing.Equal(candidate) {
				dup = true
			}
		}
		if !dup {
			out = append(out, candidate)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Before(out[j]) })
	return out
}

// firstWallAtOrAfter finds the first instant whose wall time is >= w.
// It is only used inside a gap, where the wall function is monotonic.
func firstWallAtOrAfter(w time.Time, loc *time.Location) time.Time {
	lo, hi := w.Add(-48*time.Hour), w.Add(48*time.Hour)
	for hi.Sub(lo) > time.Second {
		mid := lo.Add(hi.Sub(lo) / 2)
		if WallOf(mid, loc).Before(w) {
			lo = mid
		} else {
			hi = mid
		}
	}
	return hi
}

// lastWallAtOrBefore finds the last instant whose wall time is <= w.
func lastWallAtOrBefore(w time.Time, loc *time.Location) time.Time {
	lo, hi := w.Add(-48*time.Hour), w.Add(48*time.Hour)
	for hi.Sub(lo) > time.Second {
		mid := lo.Add(hi.Sub(lo) / 2)
		if WallOf(mid, loc).After(w) {
			hi = mid
		} else {
			lo = mid
		}
	}
	return lo
}

// WindowInterval converts a local wall window to absolute time.
// When the window crosses a gap it is clipped; when it crosses a fold it spans
// both occurrences (earliest start, latest end).
func WindowInterval(startWall, endWall time.Time, loc *time.Location) (Interval, bool) {
	starts := ResolveWall(startWall, loc)
	ends := ResolveWall(endWall, loc)

	var start time.Time
	if len(starts) > 0 {
		start = starts[0]
	} else {
		start = firstWallAtOrAfter(startWall, loc)
	}
	var end time.Time
	if len(ends) > 0 {
		end = ends[len(ends)-1]
	} else {
		end = lastWallAtOrBefore(endWall, loc)
	}
	if !end.After(start) {
		return Interval{}, false
	}
	return Interval{Start: start, End: end}, true
}

// Merge sorts and unions overlapping or adjacent intervals.
func Merge(in []Interval) []Interval {
	if len(in) == 0 {
		return nil
	}
	cp := append([]Interval(nil), in...)
	sort.Slice(cp, func(i, j int) bool {
		if cp[i].Start.Equal(cp[j].Start) {
			return cp[i].End.Before(cp[j].End)
		}
		return cp[i].Start.Before(cp[j].Start)
	})
	out := []Interval{cp[0]}
	for _, iv := range cp[1:] {
		last := &out[len(out)-1]
		if !iv.Start.After(last.End) { // overlap or adjacent
			if iv.End.After(last.End) {
				last.End = iv.End
			}
			continue
		}
		out = append(out, iv)
	}
	return out
}

// Subtract removes busy from windows. Both are merged internally.
func Subtract(windows, busy []Interval) []Interval {
	windows = Merge(windows)
	busy = Merge(busy)
	var out []Interval
	for _, w := range windows {
		segments := []Interval{w}
		for _, b := range busy {
			var next []Interval
			for _, seg := range segments {
				if !seg.Intersects(b) {
					next = append(next, seg)
					continue
				}
				if seg.Start.Before(b.Start) {
					next = append(next, Interval{Start: seg.Start, End: b.Start})
				}
				if b.End.Before(seg.End) {
					next = append(next, Interval{Start: b.End, End: seg.End})
				}
			}
			segments = next
			if len(segments) == 0 {
				break
			}
		}
		out = append(out, segments...)
	}
	return out
}
