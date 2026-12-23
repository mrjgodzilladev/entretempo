// Package metrics is a dependency-free Prometheus text registry with a bounded
// label set: HTTP method and status code only. It never records paths, user
// ids, e-mails or other high-cardinality/personal values.
package metrics

import (
	"fmt"
	"io"
	"sort"
	"sync"
	"time"
)

// Latency buckets in seconds.
var durationBuckets = []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5}

type requestKey struct {
	method string
	status int
}

// Registry holds process-local counters.
type Registry struct {
	started time.Time
	version string

	mu            sync.Mutex
	requests      map[requestKey]uint64
	buckets       []uint64 // non-cumulative per bucket, then +Inf
	durationSum   float64
	durationCount uint64
	bookings      uint64
	conflicts     uint64
	dbErrors      uint64
}

// New builds a registry.
func New(version string) *Registry {
	return &Registry{
		started:  time.Now(),
		version:  version,
		requests: map[requestKey]uint64{},
		buckets:  make([]uint64, len(durationBuckets)+1),
	}
}

// ObserveHTTP records one completed request.
func (r *Registry) ObserveHTTP(method string, status int, d time.Duration) {
	sec := d.Seconds()
	r.mu.Lock()
	defer r.mu.Unlock()
	r.requests[requestKey{method: method, status: status}]++
	r.durationSum += sec
	r.durationCount++
	for i, b := range durationBuckets {
		if sec <= b {
			r.buckets[i]++
			return
		}
	}
	r.buckets[len(durationBuckets)]++
}

// IncBookingCreated counts a committed booking creation.
func (r *Registry) IncBookingCreated() { r.inc(&r.bookings) }

// IncBookingConflict counts a rejected overlapping/out-of-window booking.
func (r *Registry) IncBookingConflict() { r.inc(&r.conflicts) }

// IncDatabaseError counts a database failure surfaced as 503.
func (r *Registry) IncDatabaseError() { r.inc(&r.dbErrors) }

func (r *Registry) inc(counter *uint64) {
	r.mu.Lock()
	*counter++
	r.mu.Unlock()
}

// Gauge is an extra value supplied at scrape time (e.g. worker age).
type Gauge struct {
	Name  string
	Help  string
	Value float64
}

// Render writes the Prometheus text exposition.
func (r *Registry) Render(w io.Writer, gauges ...Gauge) {
	r.mu.Lock()
	requests := make(map[requestKey]uint64, len(r.requests))
	for k, v := range r.requests {
		requests[k] = v
	}
	buckets := append([]uint64(nil), r.buckets...)
	sum, count := r.durationSum, r.durationCount
	bookings, conflicts, dbErrors := r.bookings, r.conflicts, r.dbErrors
	r.mu.Unlock()

	fmt.Fprintln(w, "# HELP entretempo_http_requests_total Completed HTTP requests.")
	fmt.Fprintln(w, "# TYPE entretempo_http_requests_total counter")
	keys := make([]requestKey, 0, len(requests))
	for k := range requests {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].method == keys[j].method {
			return keys[i].status < keys[j].status
		}
		return keys[i].method < keys[j].method
	})
	for _, k := range keys {
		fmt.Fprintf(w, "entretempo_http_requests_total{method=%q,status=%q} %d\n", k.method, fmt.Sprint(k.status), requests[k])
	}

	fmt.Fprintln(w, "# HELP entretempo_http_request_duration_seconds HTTP request latency.")
	fmt.Fprintln(w, "# TYPE entretempo_http_request_duration_seconds histogram")
	var cumulative uint64
	for i, b := range durationBuckets {
		cumulative += buckets[i]
		fmt.Fprintf(w, "entretempo_http_request_duration_seconds_bucket{le=%q} %d\n", fmt.Sprintf("%g", b), cumulative)
	}
	cumulative += buckets[len(durationBuckets)]
	fmt.Fprintf(w, "entretempo_http_request_duration_seconds_bucket{le=\"+Inf\"} %d\n", cumulative)
	fmt.Fprintf(w, "entretempo_http_request_duration_seconds_sum %g\n", sum)
	fmt.Fprintf(w, "entretempo_http_request_duration_seconds_count %d\n", count)

	writeCounter(w, "entretempo_bookings_created_total", "Committed booking creations.", bookings)
	writeCounter(w, "entretempo_booking_conflicts_total", "Rejected booking conflicts.", conflicts)
	writeCounter(w, "entretempo_database_errors_total", "Database failures mapped to 503.", dbErrors)

	fmt.Fprintln(w, "# HELP entretempo_build_info Build metadata.")
	fmt.Fprintln(w, "# TYPE entretempo_build_info gauge")
	fmt.Fprintf(w, "entretempo_build_info{version=%q} 1\n", r.version)
	fmt.Fprintln(w, "# HELP entretempo_uptime_seconds Process uptime.")
	fmt.Fprintln(w, "# TYPE entretempo_uptime_seconds gauge")
	fmt.Fprintf(w, "entretempo_uptime_seconds %g\n", time.Since(r.started).Seconds())

	for _, g := range gauges {
		if g.Help != "" {
			fmt.Fprintf(w, "# HELP %s %s\n", g.Name, g.Help)
		}
		fmt.Fprintf(w, "# TYPE %s gauge\n", g.Name)
		fmt.Fprintf(w, "%s %g\n", g.Name, g.Value)
	}
}

func writeCounter(w io.Writer, name, help string, value uint64) {
	fmt.Fprintf(w, "# HELP %s %s\n", name, help)
	fmt.Fprintf(w, "# TYPE %s counter\n", name)
	fmt.Fprintf(w, "%s %d\n", name, value)
}
