package httpserver

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"appointmenthub.local/app/internal/config"
	"appointmenthub.local/app/internal/metrics"
)

func TestMetricsEndpointAccess(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	s := New(Deps{
		Config:  config.Config{MetricsToken: "s3cret"},
		Log:     log,
		Metrics: metrics.New("test"),
	})
	h := s.Handler()

	call := func(auth string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "/metrics", nil)
		if auth != "" {
			r.Header.Set("Authorization", auth)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}

	if got := call("").Code; got != http.StatusUnauthorized {
		t.Fatalf("missing token: %d", got)
	}
	if got := call("Bearer wrong").Code; got != http.StatusUnauthorized {
		t.Fatalf("wrong token: %d", got)
	}
	w := call("Bearer s3cret")
	if w.Code != http.StatusOK {
		t.Fatalf("valid token: %d %s", w.Code, w.Body.String())
	}
	if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/plain") {
		t.Fatalf("content type: %q", ct)
	}
	if !strings.Contains(w.Body.String(), `entretempo_build_info{version="test"} 1`) {
		t.Fatalf("missing build info:\n%s", w.Body.String())
	}

	// Without a configured token the route does not exist at all.
	open := New(Deps{Config: config.Config{}, Log: log, Metrics: metrics.New("test")})
	r := httptest.NewRequest("GET", "/metrics", nil)
	rec := httptest.NewRecorder()
	open.Handler().ServeHTTP(rec, r)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("unconfigured metrics: %d", rec.Code)
	}
}
