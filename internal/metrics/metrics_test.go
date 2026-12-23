package metrics

import (
	"bytes"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestRenderBoundedLabels(t *testing.T) {
	r := New("test-version")
	r.ObserveHTTP("GET", 200, 10*time.Millisecond)
	r.ObserveHTTP("GET", 200, 3*time.Second)
	r.ObserveHTTP("POST", 409, 60*time.Millisecond)
	r.IncBookingCreated()
	r.IncBookingConflict()
	r.IncDatabaseError()

	var buf bytes.Buffer
	r.Render(&buf, Gauge{Name: "entretempo_worker_last_seen_age_seconds", Help: "Age.", Value: 12})
	out := buf.String()
	for _, want := range []string{
		`entretempo_http_requests_total{method="GET",status="200"} 2`,
		`entretempo_http_requests_total{method="POST",status="409"} 1`,
		`entretempo_http_request_duration_seconds_bucket{le="0.01"} 1`,
		`entretempo_http_request_duration_seconds_bucket{le="0.1"} 2`,
		`entretempo_http_request_duration_seconds_bucket{le="+Inf"} 3`,
		`entretempo_http_request_duration_seconds_count 3`,
		"entretempo_bookings_created_total 1",
		"entretempo_booking_conflicts_total 1",
		"entretempo_database_errors_total 1",
		`entretempo_build_info{version="test-version"} 1`,
		"entretempo_worker_last_seen_age_seconds 12",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "/api/") || strings.Contains(out, "@") {
		t.Fatal("metric output contains a path or an e-mail")
	}
}

func TestConcurrentObservation(t *testing.T) {
	r := New("test")
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			r.ObserveHTTP("GET", 200, time.Duration(i)*time.Millisecond)
			r.IncBookingCreated()
		}(i)
	}
	wg.Wait()
	var buf bytes.Buffer
	r.Render(&buf)
	if !strings.Contains(buf.String(), `entretempo_http_requests_total{method="GET",status="200"} 50`) {
		t.Fatalf("lost observations:\n%s", buf.String())
	}
	if !strings.Contains(buf.String(), "entretempo_bookings_created_total 50") {
		t.Fatal("lost booking counter increments")
	}
}
