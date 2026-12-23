package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"appointmenthub.local/app/internal/config"
	"appointmenthub.local/app/internal/health"
	"appointmenthub.local/app/internal/i18n"
)

type fakePinger struct{ err error }

func (f fakePinger) Ping(context.Context) error { return f.err }

func testServer(t *testing.T, pinger health.Pinger) *Server {
	t.Helper()
	tr, err := i18n.New("pt-BR")
	if err != nil {
		t.Fatalf("i18n: %v", err)
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	return New(Deps{
		Config: config.Config{Version: "test", DefaultLocale: "pt-BR"},
		Log:    log,
		Health: &health.Service{DB: pinger, Version: "test"},
		I18N:   tr,
	})
}

func TestHealthAndMeta(t *testing.T) {
	h := testServer(t, fakePinger{}).Handler()

	for _, path := range []string{"/healthz", "/readyz"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status %d body %s", path, rec.Code, rec.Body.String())
		}
		if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
			t.Fatalf("%s: content type %q", path, ct)
		}
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/meta", nil)
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("meta: status %d", rec.Code)
	}
	var meta map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &meta); err != nil {
		t.Fatalf("meta json: %v", err)
	}
	if meta["locale"] != "en" || meta["name"] != "AppointmentHub" {
		t.Fatalf("unexpected meta: %+v", meta)
	}
}

func TestReadyDegraded(t *testing.T) {
	h := testServer(t, fakePinger{err: errors.New("down")}).Handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d", rec.Code)
	}
}

func TestNotFoundIsJSON(t *testing.T) {
	h := testServer(t, fakePinger{}).Handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/does-not-exist", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
	var env errorEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("json: %v (body %s)", err, rec.Body.String())
	}
	if env.Error.Code != "not_found" || env.Error.RequestID == "" {
		t.Fatalf("unexpected envelope: %+v", env)
	}
}

func TestSecurityHeadersAndRequestID(t *testing.T) {
	h := testServer(t, fakePinger{}).Handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	for _, key := range []string{
		"X-Content-Type-Options", "X-Frame-Options", "Referrer-Policy",
		"Content-Security-Policy", "Permissions-Policy", "X-Request-ID",
	} {
		if rec.Header().Get(key) == "" {
			t.Fatalf("missing header %s", key)
		}
	}
}

func TestRecoverer(t *testing.T) {
	s := testServer(t, fakePinger{})
	panicking := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") })
	rec := httptest.NewRecorder()
	s.recoverer(panicking).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "boom") {
		t.Fatalf("panic detail leaked: %s", rec.Body.String())
	}
}
