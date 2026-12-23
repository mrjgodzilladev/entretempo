// Package httpserver wires HTTP routes and middleware.
package httpserver

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"path"
	"strings"
	"time"

	"appointmenthub.local/app/internal/apperr"
	"appointmenthub.local/app/internal/config"
	"appointmenthub.local/app/internal/health"
	"appointmenthub.local/app/internal/i18n"
	"appointmenthub.local/app/internal/identity"
	"appointmenthub.local/app/internal/logging"
	"appointmenthub.local/app/internal/metrics"
	"appointmenthub.local/app/internal/scheduling"
)

// Server holds HTTP dependencies.
type Server struct {
	cfg         config.Config
	log         *slog.Logger
	health      *health.Service
	i18n        *i18n.Translator
	static      fs.FS
	auth        *identity.AuthService
	sessions    *identity.SessionService
	sched       *scheduling.Service
	publicLimit identity.RateLimiter
	availLimit  identity.RateLimiter
	metrics     *metrics.Registry
}

// Deps groups Server dependencies.
type Deps struct {
	Config      config.Config
	Log         *slog.Logger
	Health      *health.Service
	I18N        *i18n.Translator
	Static      fs.FS
	Auth        *identity.AuthService
	Sessions    *identity.SessionService
	Scheduling  *scheduling.Service
	PublicLimit identity.RateLimiter
	AvailLimit  identity.RateLimiter
	Metrics     *metrics.Registry
}

// New builds a Server. Optional dependencies may be nil in unit tests.
func New(d Deps) *Server {
	return &Server{
		cfg: d.Config, log: d.Log, health: d.Health, i18n: d.I18N, static: d.Static,
		auth: d.Auth, sessions: d.Sessions, sched: d.Scheduling,
		publicLimit: d.PublicLimit, availLimit: d.AvailLimit, metrics: d.Metrics,
	}
}

// Handler returns the fully wrapped HTTP handler.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleLive)
	mux.HandleFunc("GET /readyz", s.handleReady)
	mux.HandleFunc("GET /api/v1/meta", s.handleMeta)
	if s.metrics != nil && s.cfg.MetricsToken != "" {
		mux.HandleFunc("GET /metrics", s.handleMetrics)
	}
	s.registerAuthRoutes(mux)
	s.registerPublicRoutes(mux)
	s.registerAdminRoutes(mux)
	if s.static != nil {
		spa := spaHandler(s.static)
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, "/api/") {
				s.handleNotFound(w, r)
				return
			}
			if r.Method != http.MethodGet && r.Method != http.MethodHead {
				s.fail(w, r, apperr.New(apperr.CodeInvalidInput, http.StatusMethodNotAllowed, "method not allowed"))
				return
			}
			spa.ServeHTTP(w, r)
		})
	} else {
		mux.HandleFunc("/", s.handleNotFound)
	}

	// Outermost first: request id -> metrics -> logging -> recover -> security -> timeout.
	return s.requestID(s.observeMetrics(s.logging(s.recoverer(s.securityHeaders(s.timeout(mux))))))
}

func (s *Server) handleLive(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.health.Live(r.Context()))
}

func (s *Server) handleReady(w http.ResponseWriter, r *http.Request) {
	report, ok := s.health.Ready(r.Context())
	status := http.StatusOK
	if !ok {
		status = http.StatusServiceUnavailable
	}
	writeJSON(w, status, report)
}

func (s *Server) handleMeta(w http.ResponseWriter, r *http.Request) {
	locale := s.i18n.Match(r.Header.Get("Accept-Language"))
	writeJSON(w, http.StatusOK, map[string]any{
		"name":    s.i18n.T(locale, "app.name"),
		"tagline": s.i18n.T(locale, "app.tagline"),
		"version": s.cfg.Version,
		"locale":  locale,
		"locales": s.i18n.Locales(),
	})
}

// handleMetrics serves Prometheus text only when METRICS_TOKEN is configured
// and presented as a bearer token. It contains no paths or personal data.
func (s *Server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if subtle.ConstantTimeCompare([]byte(token), []byte(s.cfg.MetricsToken)) != 1 {
		w.Header().Set("WWW-Authenticate", `Bearer realm="metrics"`)
		s.fail(w, r, apperr.Unauthorized("metrics token required"))
		return
	}
	var gauges []metrics.Gauge
	if s.sched != nil {
		if age, err := s.sched.WorkerAgeSeconds(r.Context()); err == nil {
			gauges = append(gauges, metrics.Gauge{
				Name:  "entretempo_worker_last_seen_age_seconds",
				Help:  "Seconds since the outbox worker heartbeat.",
				Value: age,
			})
		}
	}
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	s.metrics.Render(w, gauges...)
}

func (s *Server) handleNotFound(w http.ResponseWriter, r *http.Request) {
	writeError(w, r, s.log, apperr.NotFound("resource not found"))
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

type errorEnvelope struct {
	Error struct {
		Code      string `json:"code"`
		Message   string `json:"message"`
		RequestID string `json:"request_id,omitempty"`
	} `json:"error"`
}

func writeError(w http.ResponseWriter, r *http.Request, log *slog.Logger, err error) {
	e := apperr.From(err)
	if e.Status >= http.StatusInternalServerError {
		log.Error("request failed", "error", e.Error(), "request_id", requestIDFrom(r.Context()))
	}
	var env errorEnvelope
	env.Error.Code = string(e.Code)
	env.Error.Message = e.Message
	env.Error.RequestID = requestIDFrom(r.Context())
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(e.Status)
	_ = json.NewEncoder(w).Encode(env)
}

func spaHandler(static fs.FS) http.Handler {
	fileServer := http.FileServerFS(static)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if p == "" || p == "." {
			p = "index.html"
		}
		if f, err := static.Open(p); err == nil {
			_ = f.Close()
			fileServer.ServeHTTP(w, r)
			return
		}
		r.URL.Path = "/"
		fileServer.ServeHTTP(w, r)
	})
}

// --- middleware ------------------------------------------------------------

type contextKey string

const requestIDKey contextKey = "request_id"

func requestIDFrom(ctx context.Context) string {
	if v, ok := ctx.Value(requestIDKey).(string); ok {
		return v
	}
	return ""
}

func (s *Server) requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		buf := make([]byte, 8)
		if _, err := rand.Read(buf); err != nil {
			buf = []byte(fmt.Sprintf("%d", time.Now().UnixNano()))
		}
		id := hex.EncodeToString(buf)
		w.Header().Set("X-Request-ID", id)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), requestIDKey, id)))
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	n, err := w.ResponseWriter.Write(b)
	w.bytes += n
	return n, err
}

func (s *Server) observeMetrics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w}
		next.ServeHTTP(sw, r)
		status := sw.status
		if status == 0 {
			status = http.StatusOK
		}
		if s.metrics != nil {
			s.metrics.ObserveHTTP(r.Method, status, time.Since(start))
		}
	})
}

func (s *Server) logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w}
		next.ServeHTTP(sw, r)
		status := sw.status
		if status == 0 {
			status = http.StatusOK
		}
		s.log.Info("http request",
			"method", r.Method,
			"path", logging.SanitizePath(r.URL.Path),
			"status", status,
			"bytes", sw.bytes,
			"duration_ms", time.Since(start).Milliseconds(),
			"request_id", requestIDFrom(r.Context()),
		)
	})
}

func (s *Server) recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				writeError(w, r, s.log, apperr.Wrap(
					apperr.CodeInternal, http.StatusInternalServerError,
					"internal error", fmt.Errorf("panic: %v", rec)))
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func (s *Server) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		h.Set("Content-Security-Policy",
			"default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; "+
				"img-src 'self' data:; connect-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) timeout(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
