// Command loadgen drives real HTTP requests against the Go server for
// AH-GOV-002 benchmarks. It is test tooling, not product code.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"sync"
	"time"
)

type options struct {
	Base           string `json:"base"`
	Scenario       string `json:"scenario"`
	Org            string `json:"org"`
	Org2           string `json:"org2"`
	Date           string `json:"date"`
	Start          string `json:"start"`
	End            string `json:"end"`
	Cookie         string `json:"-"`
	CSRF           string `json:"-"`
	Out            string `json:"-"`
	Clients        int    `json:"clients"`
	Requests       int    `json:"requests_per_client"`
	Provider       int64  `json:"provider"`
	Provider2      int64  `json:"provider2"`
	Service        int64  `json:"service"`
	Service2       int64  `json:"service2"`
	TargetProvider int64  `json:"target_provider"`
	Booking        int64  `json:"booking"`
}

type result struct {
	Client    int     `json:"client"`
	Attempt   int     `json:"attempt"`
	Status    int     `json:"status"`
	Code      string  `json:"code,omitempty"`
	LatencyMS float64 `json:"latency_ms"`
}

func main() {
	var o options
	flag.StringVar(&o.Base, "base", "http://127.0.0.1:8080", "server base URL")
	flag.StringVar(&o.Scenario, "scenario", "availability", "availability|book_same|book_providers|book_orgs|book_vs_block|idem|block|cancel|reschedule|transfer")
	flag.StringVar(&o.Org, "org", "bench-a", "organization slug")
	flag.StringVar(&o.Org2, "org2", "bench-b", "second organization slug")
	flag.StringVar(&o.Date, "date", "2027-01-05", "availability date (YYYY-MM-DD)")
	flag.StringVar(&o.Start, "start", "2027-01-05T12:00:00Z", "booking/target start (RFC3339)")
	flag.StringVar(&o.End, "end", "", "block end (RFC3339); default start+1h")
	flag.StringVar(&o.Cookie, "cookie", "", "session cookie value")
	flag.StringVar(&o.CSRF, "csrf", "", "CSRF token")
	flag.StringVar(&o.Out, "out", "", "output JSON file")
	flag.IntVar(&o.Clients, "clients", 10, "concurrent clients")
	flag.IntVar(&o.Requests, "requests", 10, "requests per client")
	flag.Int64Var(&o.Provider, "provider", 1, "provider id")
	flag.Int64Var(&o.Provider2, "provider2", 6, "second organization provider id")
	flag.Int64Var(&o.Service, "service", 1, "service id")
	flag.Int64Var(&o.Service2, "service2", 4, "second organization service id")
	flag.Int64Var(&o.TargetProvider, "target-provider", 2, "transfer target provider")
	flag.Int64Var(&o.Booking, "booking", 1, "booking id for cancel")
	flag.Parse()

	if o.Clients < 1 || o.Requests < 1 {
		fmt.Fprintln(os.Stderr, "clients and requests must be >= 1")
		os.Exit(2)
	}

	transport := &http.Transport{MaxIdleConns: 500, MaxIdleConnsPerHost: 500, MaxConnsPerHost: 500}
	client := &http.Client{Timeout: 20 * time.Second, Transport: transport}

	started := time.Now()
	results := run(client, o)
	elapsed := time.Since(started)

	payload := map[string]any{
		"config":  o,
		"summary": summarize(results, elapsed),
		"results": results,
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if o.Out != "" {
		if err := os.WriteFile(o.Out, raw, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	fmt.Println(string(raw))
}

func run(client *http.Client, o options) []result {
	gate := make(chan struct{})
	ch := make(chan result, o.Clients*o.Requests)
	var wg sync.WaitGroup
	for i := 0; i < o.Clients; i++ {
		wg.Add(1)
		go func(clientID int) {
			defer wg.Done()
			<-gate
			for attempt := 0; attempt < o.Requests; attempt++ {
				ch <- do(client, o, clientID, attempt)
			}
		}(i)
	}
	close(gate)
	go func() { wg.Wait(); close(ch) }()

	out := make([]result, 0, o.Clients*o.Requests)
	for r := range ch {
		out = append(out, r)
	}
	return out
}

func do(client *http.Client, o options, clientID, attempt int) result {
	method, path, body, headers := build(o, clientID, attempt)

	var reader io.Reader
	if body != "" {
		reader = bytes.NewBufferString(body)
	}
	req, err := http.NewRequest(method, o.Base+path, reader)
	if err != nil {
		return result{Client: clientID, Attempt: attempt, Code: "build_error"}
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	start := time.Now()
	resp, err := client.Do(req)
	latency := float64(time.Since(start).Microseconds()) / 1000.0
	if err != nil {
		return result{Client: clientID, Attempt: attempt, Status: 0, Code: "network_error", LatencyMS: latency}
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))

	code := ""
	var env struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if json.Unmarshal(raw, &env) == nil {
		code = env.Error.Code
	}
	return result{Client: clientID, Attempt: attempt, Status: resp.StatusCode, Code: code, LatencyMS: latency}
}

func build(o options, clientID, attempt int) (method, path, body string, headers map[string]string) {
	headers = map[string]string{}
	org, provider, service := o.Org, o.Provider, o.Service

	switch o.Scenario {
	case "availability":
		path = fmt.Sprintf("/api/v1/public/%s/availability?service_id=%d&provider_id=%d&from=%s&to=%s",
			org, service, provider, o.Date, o.Date)
		return http.MethodGet, path, "", headers

	case "book_same", "book_providers", "book_orgs", "idem":
		if o.Scenario == "book_providers" {
			provider = o.Provider + int64(clientID%5)
		}
		if o.Scenario == "book_orgs" && clientID%2 == 1 {
			org, provider, service = o.Org2, o.Provider2, o.Service2
		}
		key := fmt.Sprintf("%s-%d-%d", o.Scenario, clientID, attempt)
		email := fmt.Sprintf("bench-%d-%d@example.test", clientID, attempt)
		if o.Scenario == "idem" {
			key = "idem-fixed-key"
			email = "bench-idem@example.test"
		}
		headers["Idempotency-Key"] = key
		body = fmt.Sprintf(`{"service_id":%d,"provider_id":%d,"start":%q,"customer_name":"Cliente Bench","customer_email":%q,"customer_phone":"","notes":""}`,
			service, provider, o.Start, email)
		path = fmt.Sprintf("/api/v1/public/%s/bookings", org)
		return http.MethodPost, path, body, headers

	case "block":
		headers["Cookie"] = "ah_session=" + o.Cookie + "; ah_csrf=" + o.CSRF
		headers["X-CSRF-Token"] = o.CSRF
		end := o.End
		if end == "" {
			end = o.Start
		}
		body = fmt.Sprintf(`{"provider_id":%d,"start":%q,"end":%q,"reason":"bench"}`,
			provider, o.Start, end)
		return http.MethodPost, "/api/v1/admin/blocks", body, headers

	case "book_vs_block":
		if clientID%2 == 0 {
			headers["Idempotency-Key"] = fmt.Sprintf("mix-%d-%d", clientID, attempt)
			body = fmt.Sprintf(`{"service_id":%d,"provider_id":%d,"start":%q,"customer_name":"Cliente Bench","customer_email":%q,"notes":""}`,
				service, provider, o.Start, fmt.Sprintf("mix-%d-%d@example.test", clientID, attempt))
			path = fmt.Sprintf("/api/v1/public/%s/bookings", org)
		} else {
			headers["Cookie"] = "ah_session=" + o.Cookie + "; ah_csrf=" + o.CSRF
			headers["X-CSRF-Token"] = o.CSRF
			body = fmt.Sprintf(`{"provider_id":%d,"start":%q,"end":%q,"reason":"bench"}`,
				provider, o.Start, o.End)
			path = "/api/v1/admin/blocks"
		}
		return http.MethodPost, path, body, headers

	case "cancel":
		headers["Cookie"] = "ah_session=" + o.Cookie + "; ah_csrf=" + o.CSRF
		headers["X-CSRF-Token"] = o.CSRF
		path = fmt.Sprintf("/api/v1/admin/bookings/%d/cancel", o.Booking)
		return http.MethodPost, path, "", headers

	case "reschedule":
		headers["Cookie"] = "ah_session=" + o.Cookie + "; ah_csrf=" + o.CSRF
		headers["X-CSRF-Token"] = o.CSRF
		booking := int64(clientID%50) + 1
		body = fmt.Sprintf(`{"start":%q}`, o.Start)
		path = fmt.Sprintf("/api/v1/admin/bookings/%d/reschedule", booking)
		return http.MethodPost, path, body, headers

	case "transfer":
		headers["Cookie"] = "ah_session=" + o.Cookie + "; ah_csrf=" + o.CSRF
		headers["X-CSRF-Token"] = o.CSRF
		booking := int64(clientID) + 1
		target := int64(2)
		if booking > 25 {
			target = 1
		}
		body = fmt.Sprintf(`{"provider_id":%d,"reason":"bench"}`, target)
		path = fmt.Sprintf("/api/v1/admin/bookings/%d/transfer", booking)
		return http.MethodPost, path, body, headers

	default:
		panic("unknown scenario " + o.Scenario)
	}
}

func summarize(rs []result, elapsed time.Duration) map[string]any {
	latencies := make([]float64, 0, len(rs))
	byStatus := map[string][]float64{}
	codes := map[string]int{}
	for _, r := range rs {
		latencies = append(latencies, r.LatencyMS)
		key := fmt.Sprintf("%d", r.Status)
		byStatus[key] = append(byStatus[key], r.LatencyMS)
		if r.Code != "" {
			codes[r.Code]++
		}
	}
	sort.Float64s(latencies)

	statuses := map[string]any{}
	for status, values := range byStatus {
		sort.Float64s(values)
		statuses[status] = map[string]any{
			"count":  len(values),
			"p50_ms": pct(values, 0.50), "p95_ms": pct(values, 0.95),
			"p99_ms": pct(values, 0.99), "max_ms": values[len(values)-1],
		}
	}

	return map[string]any{
		"count":           len(rs),
		"elapsed_seconds": elapsed.Seconds(),
		"throughput_rps":  float64(len(rs)) / elapsed.Seconds(),
		"p50_ms":          pct(latencies, 0.50),
		"p95_ms":          pct(latencies, 0.95),
		"p99_ms":          pct(latencies, 0.99),
		"max_ms":          latencies[len(latencies)-1],
		"by_status":       statuses,
		"error_codes":     codes,
	}
}

func pct(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	k := float64(len(sorted)-1) * p
	f := int(k)
	c := f + 1
	if c >= len(sorted) {
		c = len(sorted) - 1
	}
	return sorted[f] + (sorted[c]-sorted[f])*(k-float64(f))
}
