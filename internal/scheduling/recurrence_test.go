package scheduling

import (
	"testing"
	"time"
)

func mustRule(t *testing.T, raw string) RecurrenceRule {
	t.Helper()
	r, err := ParseRecurrenceRule(raw)
	if err != nil {
		t.Fatalf("parse %q: %v", raw, err)
	}
	return r
}

func TestRecurrenceParseSubset(t *testing.T) {
	r := mustRule(t, "FREQ=WEEKLY;BYDAY=TH,TU;COUNT=8")
	if got := r.String(); got != "FREQ=WEEKLY;COUNT=8;BYDAY=TU,TH" {
		t.Fatalf("canonical = %q", got)
	}
	for _, raw := range []string{
		"FREQ=WEEKLY",         // infinite
		"FREQ=HOURLY;COUNT=2", // unsupported freq
		"FREQ=DAILY;COUNT=2;UNTIL=20270101T000000Z", // both
		"FREQ=DAILY;COUNT=2;BYDAY=MO",               // byday outside weekly
		"FREQ=WEEKLY;COUNT=2;BYMONTHDAY=1",          // bymonthday outside monthly
		"FREQ=DAILY;COUNT=2;WKST=MO",                // unsupported key
		"FREQ=DAILY;COUNT=0",
		"FREQ=DAILY;COUNT=999",
		"FREQ=DAILY;INTERVAL=0;COUNT=2",
		"FREQ=DAILY;COUNT=2;COUNT=3",
	} {
		if _, err := ParseRecurrenceRule(raw); err == nil {
			t.Errorf("accepted %q", raw)
		}
	}
}

func TestRecurrenceWeekly(t *testing.T) {
	r := mustRule(t, "FREQ=WEEKLY;BYDAY=TU,TH;COUNT=5")
	loc, _ := time.LoadLocation("America/Sao_Paulo")
	start := time.Date(2027, 1, 5, 9, 0, 0, 0, time.UTC) // Tuesday wall
	out, err := r.Expand(start, loc, 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Occurrences) != 5 || out.Truncated {
		t.Fatalf("len=%d truncated=%v", len(out.Occurrences), out.Truncated)
	}
	want := []string{"2027-01-05", "2027-01-07", "2027-01-12", "2027-01-14", "2027-01-19"}
	for i, occ := range out.Occurrences {
		if got := occ.Local.Format("2006-01-02"); got != want[i] {
			t.Errorf("occurrence %d = %s, want %s", i, got, want[i])
		}
		if occ.Local.Hour() != 9 || occ.Instant.In(loc).Hour() != 9 {
			t.Errorf("occurrence %d lost 09:00 wall time: %v / %v", i, occ.Local, occ.Instant.In(loc))
		}
	}
}

func TestRecurrenceDSTGapIsSkippedAndNotCounted(t *testing.T) {
	r := mustRule(t, "FREQ=DAILY;COUNT=5")
	loc, _ := time.LoadLocation("America/New_York")
	start := time.Date(2027, 3, 12, 2, 30, 0, 0, time.UTC)
	out, err := r.Expand(start, loc, 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Occurrences) != 5 {
		t.Fatalf("len=%d, want 5 resolved occurrences", len(out.Occurrences))
	}
	for _, occ := range out.Occurrences {
		if occ.Local.Format("2006-01-02") == "2027-03-14" {
			t.Fatal("nonexistent 02:30 on spring-forward day was emitted")
		}
	}
	last := out.Occurrences[len(out.Occurrences)-1].Local.Format("2006-01-02")
	if last != "2027-03-17" {
		t.Fatalf("last = %s, want 2027-03-17 (gap did not consume COUNT)", last)
	}
}

func TestRecurrenceDSTFoldUsesEarliestInstant(t *testing.T) {
	r := mustRule(t, "FREQ=WEEKLY;COUNT=3")
	loc, _ := time.LoadLocation("America/New_York")
	start := time.Date(2027, 10, 31, 1, 30, 0, 0, time.UTC) // fold day
	out, err := r.Expand(start, loc, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Occurrences) != 3 {
		t.Fatalf("len=%d", len(out.Occurrences))
	}
	_, off0 := out.Occurrences[0].Instant.In(loc).Zone()
	_, off1 := out.Occurrences[1].Instant.In(loc).Zone()
	if off0 != -4*3600 || off1 != -4*3600 {
		t.Fatalf("fold must pick the earliest (-04), got %d then %d", off0, off1)
	}
}

func TestRecurrenceMonthlySkipsInvalidDays(t *testing.T) {
	r := mustRule(t, "FREQ=MONTHLY;BYMONTHDAY=31;COUNT=6")
	loc, _ := time.LoadLocation("UTC")
	start := time.Date(2027, 1, 31, 9, 0, 0, 0, time.UTC)
	out, err := r.Expand(start, loc, 20)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"2027-01-31", "2027-03-31", "2027-05-31", "2027-07-31", "2027-08-31", "2027-10-31"}
	if len(out.Occurrences) != len(want) {
		t.Fatalf("len=%d", len(out.Occurrences))
	}
	for i, occ := range out.Occurrences {
		if got := occ.Local.Format("2006-01-02"); got != want[i] {
			t.Errorf("%d = %s, want %s", i, got, want[i])
		}
	}
}

func TestRecurrenceUntilAndBounds(t *testing.T) {
	r := mustRule(t, "FREQ=DAILY;UNTIL=20270110T120000Z")
	loc, _ := time.LoadLocation("America/Sao_Paulo")
	start := time.Date(2027, 1, 8, 9, 0, 0, 0, time.UTC)
	out, err := r.Expand(start, loc, 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Occurrences) != 3 {
		t.Fatalf("until: %d occurrences, want 3", len(out.Occurrences))
	}

	far := mustRule(t, "FREQ=DAILY;UNTIL=20990101T000000Z")
	out, err = far.Expand(start, loc, 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Occurrences) != 50 || !out.Truncated {
		t.Fatalf("cap: len=%d truncated=%v", len(out.Occurrences), out.Truncated)
	}
	prev := time.Time{}
	for _, occ := range out.Occurrences {
		if !prev.IsZero() && !occ.Instant.After(prev) {
			t.Fatal("occurrences are not strictly increasing")
		}
		prev = occ.Instant
	}
}

func FuzzRecurrenceExpand(f *testing.F) {
	for _, seed := range []string{
		"FREQ=DAILY;COUNT=5",
		"FREQ=WEEKLY;BYDAY=MO,WE;COUNT=7",
		"FREQ=MONTHLY;BYMONTHDAY=31;COUNT=4",
		"FREQ=WEEKLY;UNTIL=20271231T000000Z",
	} {
		f.Add(seed, 9, 0)
	}
	loc, _ := time.LoadLocation("America/New_York")
	f.Fuzz(func(t *testing.T, raw string, hour, minute int) {
		if hour < 0 {
			hour = -hour
		}
		if minute < 0 {
			minute = -minute
		}
		r, err := ParseRecurrenceRule(raw)
		if err != nil {
			return
		}
		start := time.Date(2027, 1, 1, hour%24, minute%60, 0, 0, time.UTC)
		out, err := r.Expand(start, loc, 25)
		if err != nil {
			return
		}
		if len(out.Occurrences) > 25 {
			t.Fatalf("expansion exceeded the cap: %d", len(out.Occurrences))
		}
		prev := time.Time{}
		for _, occ := range out.Occurrences {
			if !prev.IsZero() && !occ.Instant.After(prev) {
				t.Fatalf("not increasing: %v then %v", prev, occ.Instant)
			}
			prev = occ.Instant
		}
	})
}
