package scheduling

// Bounded RFC 5545 recurrence expansion (strict subset). It is a preview and
// export primitive: recurring booking series are not persisted yet.

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"appointmenthub.local/app/internal/authz"
)

// MaxRecurrenceOccurrences caps any expansion.
const MaxRecurrenceOccurrences = 366

// RecurrenceHorizon caps the wall-clock span of an expansion.
const recurrenceHorizonYears = 2

// RecurrenceRule is the supported subset: DAILY, WEEKLY (BYDAY) and MONTHLY
// (BYMONTHDAY), with mandatory COUNT or UNTIL and INTERVAL 1-52.
type RecurrenceRule struct {
	Freq       string
	Interval   int
	Count      int
	Until      *time.Time
	ByDay      []time.Weekday
	ByMonthDay []int
}

var weekdayCodes = map[string]time.Weekday{
	"SU": time.Sunday, "MO": time.Monday, "TU": time.Tuesday, "WE": time.Wednesday,
	"TH": time.Thursday, "FR": time.Friday, "SA": time.Saturday,
}

// ParseRecurrenceRule parses the strict subset and rejects everything else
// rather than pretending full RFC 5545 support.
func ParseRecurrenceRule(raw string) (RecurrenceRule, error) {
	r := RecurrenceRule{Interval: 1}
	seen := map[string]bool{}
	for _, part := range strings.Split(strings.TrimSpace(raw), ";") {
		if part == "" {
			continue
		}
		kv := strings.SplitN(part, "=", 2)
		if len(kv) != 2 {
			return r, fmt.Errorf("%w: malformed RRULE part %q", ErrInvalidInput, part)
		}
		key, value := strings.ToUpper(strings.TrimSpace(kv[0])), strings.TrimSpace(kv[1])
		if seen[key] {
			return r, fmt.Errorf("%w: duplicate RRULE key %s", ErrInvalidInput, key)
		}
		seen[key] = true
		switch key {
		case "FREQ":
			switch strings.ToUpper(value) {
			case "DAILY", "WEEKLY", "MONTHLY":
				r.Freq = strings.ToUpper(value)
			default:
				return r, fmt.Errorf("%w: unsupported FREQ %q (DAILY, WEEKLY, MONTHLY)", ErrInvalidInput, value)
			}
		case "INTERVAL":
			n, err := strconv.Atoi(value)
			if err != nil || n < 1 || n > 52 {
				return r, fmt.Errorf("%w: INTERVAL must be 1-52", ErrInvalidInput)
			}
			r.Interval = n
		case "COUNT":
			n, err := strconv.Atoi(value)
			if err != nil || n < 1 || n > MaxRecurrenceOccurrences {
				return r, fmt.Errorf("%w: COUNT must be 1-%d", ErrInvalidInput, MaxRecurrenceOccurrences)
			}
			r.Count = n
		case "UNTIL":
			until, err := parseUntil(value)
			if err != nil {
				return r, err
			}
			r.Until = &until
		case "BYDAY":
			if value == "" {
				return r, fmt.Errorf("%w: empty BYDAY", ErrInvalidInput)
			}
			for _, code := range strings.Split(strings.ToUpper(value), ",") {
				wd, ok := weekdayCodes[strings.TrimSpace(code)]
				if !ok {
					return r, fmt.Errorf("%w: invalid BYDAY %q", ErrInvalidInput, code)
				}
				r.ByDay = append(r.ByDay, wd)
			}
		case "BYMONTHDAY":
			for _, rawDay := range strings.Split(value, ",") {
				day, err := strconv.Atoi(strings.TrimSpace(rawDay))
				if err != nil || day < 1 || day > 31 {
					return r, fmt.Errorf("%w: BYMONTHDAY must be 1-31", ErrInvalidInput)
				}
				r.ByMonthDay = append(r.ByMonthDay, day)
			}
		default:
			return r, fmt.Errorf("%w: unsupported RRULE key %s", ErrInvalidInput, key)
		}
	}
	if r.Freq == "" {
		return r, fmt.Errorf("%w: FREQ is required", ErrInvalidInput)
	}
	if (r.Count == 0) == (r.Until == nil) {
		return r, fmt.Errorf("%w: exactly one of COUNT or UNTIL is required", ErrInvalidInput)
	}
	if len(r.ByDay) > 0 && r.Freq != "WEEKLY" {
		return r, fmt.Errorf("%w: BYDAY is only supported with WEEKLY", ErrInvalidInput)
	}
	if len(r.ByMonthDay) > 0 && r.Freq != "MONTHLY" {
		return r, fmt.Errorf("%w: BYMONTHDAY is only supported with MONTHLY", ErrInvalidInput)
	}
	return r, nil
}

func parseUntil(value string) (time.Time, error) {
	for _, layout := range []string{"20060102T150405Z", "20060102"} {
		if t, err := time.Parse(layout, value); err == nil {
			if layout == "20060102" {
				// RFC 5545: UNTIL with a date is inclusive; treat it as end of day UTC.
				t = t.Add(24*time.Hour - time.Second)
			}
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("%w: UNTIL must be YYYYMMDD or YYYYMMDDTHHMMSSZ", ErrInvalidInput)
}

// String renders the canonical supported form.
func (r RecurrenceRule) String() string {
	parts := []string{"FREQ=" + r.Freq}
	if r.Interval > 1 {
		parts = append(parts, "INTERVAL="+strconv.Itoa(r.Interval))
	}
	if r.Count > 0 {
		parts = append(parts, "COUNT="+strconv.Itoa(r.Count))
	}
	if r.Until != nil {
		parts = append(parts, "UNTIL="+r.Until.UTC().Format("20060102T150405Z"))
	}
	if len(r.ByDay) > 0 {
		var codes []string
		for wd := time.Sunday; wd <= time.Saturday; wd++ {
			for _, have := range r.ByDay {
				if have == wd {
					for code, mapped := range weekdayCodes {
						if mapped == wd {
							codes = append(codes, code)
						}
					}
				}
			}
		}
		parts = append(parts, "BYDAY="+strings.Join(codes, ","))
	}
	if len(r.ByMonthDay) > 0 {
		var days []string
		for _, d := range r.ByMonthDay {
			days = append(days, strconv.Itoa(d))
		}
		parts = append(parts, "BYMONTHDAY="+strings.Join(days, ","))
	}
	return strings.Join(parts, ";")
}

// Occurrence is one expanded start in wall time and absolute instant.
type Occurrence struct {
	Local   time.Time `json:"start_local"`
	Instant time.Time `json:"start_at"`
}

// RecurrenceExpansion is a bounded result.
type RecurrenceExpansion struct {
	Occurrences []Occurrence `json:"occurrences"`
	Truncated   bool         `json:"truncated"`
}

// Expand generates occurrences from a wall-clock start in loc.
// Policy: nonexistent wall times (DST gap) are skipped and do not count toward
// COUNT; ambiguous wall times (fold) use the earliest instant.
func (r RecurrenceRule) Expand(startLocal time.Time, loc *time.Location, max int) (RecurrenceExpansion, error) {
	if loc == nil {
		return RecurrenceExpansion{}, fmt.Errorf("%w: timezone required", ErrInvalidInput)
	}
	if max <= 0 || max > MaxRecurrenceOccurrences {
		max = MaxRecurrenceOccurrences
	}
	start := time.Date(startLocal.Year(), startLocal.Month(), startLocal.Day(),
		startLocal.Hour(), startLocal.Minute(), 0, 0, time.UTC)
	horizon := start.AddDate(recurrenceHorizonYears, 0, 0)

	desired := r.Count
	if desired == 0 || desired > max {
		desired = max
	}
	result := RecurrenceExpansion{Occurrences: []Occurrence{}}
	seen := map[string]bool{}

	emit := func(wall time.Time) bool {
		if wall.After(horizon) {
			result.Truncated = true
			return false
		}
		instants := ResolveWall(wall, loc)
		if len(instants) == 0 {
			return true // gap: skip, do not count
		}
		instant := instants[0] // fold: earliest
		if r.Until != nil && instant.After(*r.Until) {
			return false
		}
		key := wall.Format("2006-01-02T15:04")
		if seen[key] {
			return true
		}
		seen[key] = true
		result.Occurrences = append(result.Occurrences, Occurrence{Local: wall, Instant: instant})
		return len(result.Occurrences) < desired
	}

	switch r.Freq {
	case "DAILY":
		for i := 0; ; i++ {
			if !emit(start.AddDate(0, 0, i*r.Interval)) {
				break
			}
			if i > recurrenceHorizonYears*400 {
				result.Truncated = true
				break
			}
		}
	case "WEEKLY":
		days := r.ByDay
		if len(days) == 0 {
			days = []time.Weekday{start.Weekday()}
		}
		sorted := append([]time.Weekday(nil), days...)
		sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
		weekStart := start.AddDate(0, 0, -int((start.Weekday()+6)%7)) // Monday
		keepGoing := true
		for week := 0; keepGoing; week++ {
			for _, wd := range sorted {
				offset := (int(wd) + 6) % 7 // Monday=0
				wall := weekStart.AddDate(0, 0, week*7*r.Interval+offset)
				if wall.Before(start) {
					continue
				}
				if !emit(wall) {
					keepGoing = false
					break
				}
			}
			if week > recurrenceHorizonYears*60 {
				result.Truncated = true
				break
			}
		}
	case "MONTHLY":
		days := r.ByMonthDay
		if len(days) == 0 {
			days = []int{start.Day()}
		}
		sorted := append([]int(nil), days...)
		sort.Ints(sorted)
		monthStart := time.Date(start.Year(), start.Month(), 1, start.Hour(), start.Minute(), 0, 0, time.UTC)
		keepGoing := true
		for month := 0; keepGoing; month++ {
			base := monthStart.AddDate(0, month*r.Interval, 0)
			for _, day := range sorted {
				wall := time.Date(base.Year(), base.Month(), day, base.Hour(), base.Minute(), 0, 0, time.UTC)
				if wall.Month() != base.Month() {
					continue // invalid date such as Feb 31
				}
				if wall.Before(start) {
					continue
				}
				if !emit(wall) {
					keepGoing = false
					break
				}
			}
			if month > recurrenceHorizonYears*12 {
				result.Truncated = true
				break
			}
		}
	default:
		return RecurrenceExpansion{}, fmt.Errorf("%w: unsupported FREQ", ErrInvalidInput)
	}
	if len(result.Occurrences) >= max && (r.Count == 0 || r.Count > max) {
		result.Truncated = true
	}
	return result, nil
}

// RecurrencePreview is the admin-facing preview service (read-only).
func (s *Service) RecurrencePreview(ctx context.Context, p *authz.Principal, rrule, startLocal, timezone string) (*RecurrenceExpansion, error) {
	if p == nil || !p.Can(authz.ActionBookingRead) {
		return nil, ErrForbidden
	}
	rule, err := ParseRecurrenceRule(rrule)
	if err != nil {
		return nil, err
	}
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid IANA timezone", ErrInvalidInput)
	}
	start, err := time.Parse("2006-01-02T15:04", startLocal)
	if err != nil {
		return nil, fmt.Errorf("%w: start_local must be YYYY-MM-DDTHH:MM", ErrInvalidInput)
	}
	out, err := rule.Expand(start, loc, MaxRecurrenceOccurrences)
	if err != nil {
		return nil, err
	}
	return &out, nil
}
