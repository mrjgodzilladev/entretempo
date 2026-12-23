package scheduling

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"appointmenthub.local/app/internal/database"
)

var (
	ErrProviderNotFound = errors.New("provider not found")
	ErrServiceNotFound  = errors.New("service not found")
	ErrInactive         = errors.New("provider or service inactive")
	ErrRangeTooLarge    = errors.New("date range too large")
)

// Slot is a bookable instant pair.
type Slot struct {
	Start time.Time
	End   time.Time
}

// Engine computes availability from rules, exceptions and the occupancy ledger.
type Engine struct {
	Now func() time.Time
}

// NewEngine builds an Engine with the real clock.
func NewEngine() *Engine { return &Engine{Now: time.Now} }

type rule struct {
	weekday       int
	start, end    time.Time
	effectiveFrom *time.Time
	effectiveTo   *time.Time
}

type exception struct {
	kind       string
	start, end *time.Time
}

// Slots returns available starts for provider's service between two local dates
// (inclusive), interpreted in the provider's timezone.
func (e *Engine) Slots(
	ctx context.Context,
	q database.Querier,
	orgID, providerID, serviceID int64,
	fromDate, toDate time.Time,
	excludeBookingID *int64,
) ([]Slot, error) {
	now := e.Now()
	if toDate.Before(fromDate) {
		return nil, fmt.Errorf("invalid date range")
	}
	if toDate.Sub(fromDate) > 62*24*time.Hour {
		return nil, ErrRangeTooLarge
	}

	var providerTZ string
	var providerActive bool
	if err := q.QueryRow(ctx, `SELECT timezone, active FROM professional WHERE id=$1 AND organization_id=$2`,
		providerID, orgID).Scan(&providerTZ, &providerActive); err != nil {
		return nil, ErrProviderNotFound
	}
	if !providerActive {
		return nil, ErrInactive
	}
	loc, err := time.LoadLocation(providerTZ)
	if err != nil {
		return nil, fmt.Errorf("invalid provider timezone %q", providerTZ)
	}

	var duration, bufferBefore, bufferAfter int
	var serviceActive bool
	if err := q.QueryRow(ctx, `SELECT duration_minutes, buffer_before_minutes, buffer_after_minutes, active
		FROM service WHERE id=$1 AND organization_id=$2`, serviceID, orgID).
		Scan(&duration, &bufferBefore, &bufferAfter, &serviceActive); err != nil {
		return nil, ErrServiceNotFound
	}
	if !serviceActive {
		return nil, ErrInactive
	}

	var minNoticeMinutes, maxAdvanceDays, incrementMinutes int
	if err := q.QueryRow(ctx, `SELECT min_notice_minutes, max_advance_days, slot_increment_minutes
		FROM organization WHERE id=$1`, orgID).Scan(&minNoticeMinutes, &maxAdvanceDays, &incrementMinutes); err != nil {
		return nil, fmt.Errorf("load organization: %w", err)
	}
	if incrementMinutes <= 0 {
		incrementMinutes = duration
	}

	firstDay := time.Date(fromDate.Year(), fromDate.Month(), fromDate.Day(), 0, 0, 0, 0, time.UTC)
	lastDay := time.Date(toDate.Year(), toDate.Month(), toDate.Day(), 0, 0, 0, 0, time.UTC)

	// Rules.
	rows, err := q.Query(ctx, `SELECT weekday, to_char(start_local,'HH24:MI'), to_char(end_local,'HH24:MI'), effective_from, effective_to
		FROM availability_rule
		WHERE provider_id=$1 AND organization_id=$2 AND active
		ORDER BY weekday, start_local`, providerID, orgID)
	if err != nil {
		return nil, err
	}
	var rules []rule
	for rows.Next() {
		var r rule
		var wd int
		var sl, el string
		if err := rows.Scan(&wd, &sl, &el, &r.effectiveFrom, &r.effectiveTo); err != nil {
			rows.Close()
			return nil, err
		}
		r.weekday = wd
		r.start = parseClock(sl)
		r.end = parseClock(el)
		rules = append(rules, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Exceptions in range.
	rows, err = q.Query(ctx, `SELECT date, kind, to_char(start_local,'HH24:MI'), to_char(end_local,'HH24:MI')
		FROM availability_exception
		WHERE provider_id=$1 AND date BETWEEN $2 AND $3`, providerID, firstDay, lastDay)
	if err != nil {
		return nil, err
	}
	exceptions := map[string][]exception{}
	for rows.Next() {
		var d time.Time
		var kind string
		var sl, el *string
		if err := rows.Scan(&d, &kind, &sl, &el); err != nil {
			rows.Close()
			return nil, err
		}
		ex := exception{kind: kind}
		if sl != nil {
			v := parseClock(*sl)
			ex.start = &v
		}
		if el != nil {
			v := parseClock(*el)
			ex.end = &v
		}
		key := d.Format("2006-01-02")
		exceptions[key] = append(exceptions[key], ex)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Holidays.
	rows, err = q.Query(ctx, `SELECT date FROM holiday WHERE organization_id=$1 AND date BETWEEN $2 AND $3`, orgID, firstDay, lastDay)
	if err != nil {
		return nil, err
	}
	holidays := map[string]bool{}
	for rows.Next() {
		var d time.Time
		if err := rows.Scan(&d); err != nil {
			rows.Close()
			return nil, err
		}
		holidays[d.Format("2006-01-02")] = true
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Busy ranges (bookings with buffers + blocks), from the first day start - buffer
	// to the last day end + buffer.
	rangeStart := time.Date(firstDay.Year(), firstDay.Month(), firstDay.Day(), 0, 0, 0, 0, loc).Add(-time.Duration(bufferBefore) * time.Minute)
	rangeEnd := time.Date(lastDay.Year(), lastDay.Month(), lastDay.Day(), 0, 0, 0, 0, loc).AddDate(0, 0, 1).Add(time.Duration(bufferAfter) * time.Minute)
	rows, err = q.Query(ctx, `SELECT lower(during), upper(during) FROM occupancy
		WHERE organization_id=$1 AND provider_id=$2 AND released_at IS NULL
		  AND during && tstzrange($3, $4, '[)')
		  AND ($5::bigint IS NULL OR booking_id IS DISTINCT FROM $5)`,
		orgID, providerID, rangeStart, rangeEnd, excludeBookingID)
	if err != nil {
		return nil, err
	}
	var busy []Interval
	for rows.Next() {
		var start, end time.Time
		if err := rows.Scan(&start, &end); err != nil {
			rows.Close()
			return nil, err
		}
		busy = append(busy, Interval{Start: start, End: end})
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Shared resources required by the service compete with provider time.
	resourceIDs, err := requiredResourceIDs(ctx, q, orgID, serviceID)
	if err != nil {
		return nil, err
	}
	if len(resourceIDs) > 0 {
		rows, err := q.Query(ctx, `SELECT lower(during), upper(during) FROM resource_occupancy
			WHERE organization_id=$1 AND resource_id = ANY($2) AND released_at IS NULL
			  AND during && tstzrange($3, $4, '[)')
			  AND ($5::bigint IS NULL OR booking_id IS DISTINCT FROM $5)`,
			orgID, resourceIDs, rangeStart, rangeEnd, excludeBookingID)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var start, end time.Time
			if err := rows.Scan(&start, &end); err != nil {
				rows.Close()
				return nil, err
			}
			busy = append(busy, Interval{Start: start, End: end})
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	busy = Merge(busy)

	durationD := time.Duration(duration) * time.Minute
	increment := time.Duration(incrementMinutes) * time.Minute
	earliest := now.Add(time.Duration(minNoticeMinutes) * time.Minute)
	latest := now.AddDate(0, 0, maxAdvanceDays)

	seen := map[int64]bool{}
	slots := []Slot{}

	for d := firstDay; !d.After(lastDay); d = d.AddDate(0, 0, 1) {
		y, m, dd := d.Date()
		key := d.Format("2006-01-02")
		dayStart := time.Date(y, m, dd, 0, 0, 0, 0, loc)
		dayEnd := dayStart.AddDate(0, 0, 1)

		var windows []Interval
		for _, r := range rules {
			if r.weekday != int(dayStart.Weekday()) {
				continue
			}
			if r.effectiveFrom != nil && d.Before(*r.effectiveFrom) {
				continue
			}
			if r.effectiveTo != nil && d.After(*r.effectiveTo) {
				continue
			}
			ws := naive(y, m, dd, r.start.Hour(), r.start.Minute())
			we := naive(y, m, dd, r.end.Hour(), r.end.Minute())
			if iv, ok := WindowInterval(ws, we, loc); ok {
				windows = append(windows, iv)
			}
		}
		if holidays[key] {
			windows = nil
		}
		for _, ex := range exceptions[key] {
			if ex.kind == "unavailable" {
				if ex.start == nil || ex.end == nil {
					windows = nil
					continue
				}
				ws := naive(y, m, dd, ex.start.Hour(), ex.start.Minute())
				we := naive(y, m, dd, ex.end.Hour(), ex.end.Minute())
				if iv, ok := WindowInterval(ws, we, loc); ok {
					windows = Subtract(windows, []Interval{iv})
				}
			} else {
				ws := naive(y, m, dd, ex.start.Hour(), ex.start.Minute())
				we := naive(y, m, dd, ex.end.Hour(), ex.end.Minute())
				if iv, ok := WindowInterval(ws, we, loc); ok {
					windows = append(windows, iv)
				}
			}
		}

		dayBusy := clip(busy, Interval{Start: dayStart.Add(-time.Duration(bufferBefore) * time.Minute), End: dayEnd.Add(time.Duration(bufferAfter) * time.Minute)})
		free := Subtract(windows, dayBusy)
		for _, seg := range free {
			// Align candidates to the increment grid anchored at local midnight,
			// so buffered occupancy does not produce odd start times.
			start := seg.Start
			if delta := start.Sub(dayStart); delta > 0 {
				if rem := delta % increment; rem != 0 {
					start = start.Add(increment - rem)
				}
			}
			for ; !start.Add(durationD).After(seg.End); start = start.Add(increment) {
				if start.Before(earliest) {
					continue
				}
				if start.After(latest) {
					break
				}
				occupied := Interval{Start: start.Add(-time.Duration(bufferBefore) * time.Minute), End: start.Add(durationD).Add(time.Duration(bufferAfter) * time.Minute)}
				if intersectsAny(occupied, dayBusy) {
					continue
				}
				if seen[start.UnixNano()] {
					continue
				}
				seen[start.UnixNano()] = true
				slots = append(slots, Slot{Start: start, End: start.Add(durationD)})
			}
		}
	}

	sort.Slice(slots, func(i, j int) bool { return slots[i].Start.Before(slots[j].Start) })
	return slots, nil
}

func intersectsAny(iv Interval, list []Interval) bool {
	for _, o := range list {
		if iv.Intersects(o) {
			return true
		}
	}
	return false
}

// parseClock turns "HH:MM" into a time whose Hour/Minute are usable.
func parseClock(s string) time.Time {
	t, _ := time.Parse("15:04", s)
	return t
}

func clip(in []Interval, window Interval) []Interval {
	var out []Interval
	for _, iv := range in {
		if !iv.Intersects(window) {
			continue
		}
		start, end := iv.Start, iv.End
		if start.Before(window.Start) {
			start = window.Start
		}
		if end.After(window.End) {
			end = window.End
		}
		out = append(out, Interval{Start: start, End: end})
	}
	return out
}
