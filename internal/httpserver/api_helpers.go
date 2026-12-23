package httpserver

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"appointmenthub.local/app/internal/apperr"
	"appointmenthub.local/app/internal/authz"
	"appointmenthub.local/app/internal/identity"
	"appointmenthub.local/app/internal/scheduling"
)

const (
	sessionCookie = "ah_session"
	csrfCookie    = "ah_csrf"
)

type ctxKey string

const sessionKey ctxKey = "session"

func sessionFrom(ctx context.Context) *identity.Session {
	v, _ := ctx.Value(sessionKey).(*identity.Session)
	return v
}

func principalFrom(s *identity.Session) *authz.Principal {
	return &authz.Principal{
		UserID: s.UserID, OrganizationID: s.OrganizationID,
		Role: authz.Role(s.Role), ProviderID: s.ProviderID, SessionID: s.ID,
	}
}

// clientIP resolves the caller address. Forwarded headers are honored only
// when the immediate peer is a configured trusted proxy; the chain is walked
// right to left and the first untrusted hop is the client. A malformed chain
// falls back to the peer address, never to a client-supplied value.
func (s *Server) clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	remote, err := netip.ParseAddr(host)
	if err != nil {
		return r.RemoteAddr
	}
	remote = remote.Unmap()
	if !trustedAddr(remote, s.cfg.TrustedProxies) {
		return remote.String()
	}

	var hops []string
	for _, line := range r.Header.Values("X-Forwarded-For") {
		hops = append(hops, strings.Split(line, ",")...)
	}
	client := remote
	for i := len(hops) - 1; i >= 0; i-- {
		addr, err := netip.ParseAddr(strings.TrimSpace(hops[i]))
		if err != nil {
			return remote.String()
		}
		addr = addr.Unmap()
		client = addr
		if !trustedAddr(addr, s.cfg.TrustedProxies) {
			return addr.String()
		}
	}
	return client.String()
}

func trustedAddr(a netip.Addr, prefixes []netip.Prefix) bool {
	for _, p := range prefixes {
		if p.Contains(a) {
			return true
		}
	}
	return false
}

func decodeJSON[T any](w http.ResponseWriter, r *http.Request, log *slog.Logger) (T, bool) {
	var v T
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&v); err != nil {
		writeError(w, r, log, apperr.Invalid("invalid JSON body"))
		return v, false
	}
	return v, true
}

// optionalReason reads an optional {"reason": "..."} body. It reports false
// only when a body was present and invalid.
func (s *Server) optionalReason(w http.ResponseWriter, r *http.Request) (string, bool) {
	if r.ContentLength <= 0 {
		return "", true
	}
	in, ok := decodeJSON[struct {
		Reason string `json:"reason"`
	}](w, r, s.log)
	if !ok {
		return "", false
	}
	if len(in.Reason) > 500 {
		writeError(w, r, s.log, apperr.Invalid("reason is too long"))
		return "", false
	}
	return in.Reason, true
}

func pathID(r *http.Request, name string) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	return id, err == nil && id > 0
}

func queryInt(r *http.Request, name string) (int64, bool) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return 0, false
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	return id, err == nil && id > 0
}

func parseDate(raw string) (time.Time, error) {
	return time.Parse("2006-01-02", raw)
}

func parseInstant(raw string) (time.Time, error) {
	return time.Parse(time.RFC3339, raw)
}

func requestHash(parts ...string) string {
	sum := sha256.Sum256([]byte(strings.Join(parts, "|")))
	return hex.EncodeToString(sum[:])
}

func (s *Server) fail(w http.ResponseWriter, r *http.Request, err error) {
	if s.metrics != nil {
		mapped := scheduling.MapPGError(err)
		switch {
		case errors.Is(mapped, scheduling.ErrUnavailable),
			errors.Is(mapped, scheduling.ErrLockTimeout),
			errors.Is(mapped, scheduling.ErrRetry):
			s.metrics.IncDatabaseError()
		case errors.Is(err, scheduling.ErrConflict):
			s.metrics.IncBookingConflict()
		}
	}
	writeError(w, r, s.log, toHTTP(err))
}

func toHTTP(err error) *apperr.Error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, identity.ErrInvalidCredentials):
		return apperr.Unauthorized("invalid credentials")
	case errors.Is(err, identity.ErrInvalidMFACode):
		return apperr.Unauthorized("invalid or expired MFA challenge")
	case errors.Is(err, identity.ErrMFAUnavailable):
		return apperr.Unavailable("mfa unavailable")
	case errors.Is(err, identity.ErrMFAAlreadyEnabled), errors.Is(err, identity.ErrMFANotEnabled):
		return apperr.Conflict("mfa state conflict")
	case errors.Is(err, identity.ErrRateLimited):
		return apperr.RateLimited("too many requests")
	case errors.Is(err, identity.ErrForbidden), errors.Is(err, scheduling.ErrForbidden):
		return apperr.Forbidden("forbidden")
	case errors.Is(err, identity.ErrEmailInUse):
		return apperr.Conflict("email already in use")
	case errors.Is(err, identity.ErrInvalidInput), errors.Is(err, scheduling.ErrInvalidInput):
		return apperr.Invalid("invalid input")
	case errors.Is(err, scheduling.ErrConflict):
		return apperr.New(apperr.CodeBookingConflict, http.StatusConflict, "time slot no longer available")
	case errors.Is(err, scheduling.ErrIdempotencyReuse):
		return apperr.New(apperr.CodeIdempotencyReuse, http.StatusUnprocessableEntity, "idempotency key reused with a different payload")
	case errors.Is(err, scheduling.ErrCancelWindow):
		return apperr.New(apperr.CodeCancellationWindow, http.StatusConflict, "cancellation window passed")
	case errors.Is(err, scheduling.ErrRescheduleLimit):
		return apperr.New(apperr.CodeRescheduleLimit, http.StatusConflict, "reschedule limit reached")
	case errors.Is(err, scheduling.ErrInvalidTransition):
		return apperr.New(apperr.CodeInvalidTransition, http.StatusConflict, "invalid booking state transition")
	case errors.Is(err, scheduling.ErrInvalidToken):
		return apperr.NotFound("resource not found")
	case errors.Is(err, scheduling.ErrNotFound), errors.Is(err, pgx.ErrNoRows):
		return apperr.NotFound("resource not found")
	case errors.Is(err, scheduling.ErrInactive):
		return apperr.Conflict("provider or service inactive")
	case errors.Is(err, scheduling.ErrLockTimeout), errors.Is(err, scheduling.ErrRetry), errors.Is(err, scheduling.ErrUnavailable):
		return apperr.Unavailable("temporarily unavailable; retry")
	case errors.Is(err, identity.ErrInvalidResetToken):
		return apperr.Invalid("invalid or expired token")
	default:
		// Infrastructure failures can surface as raw pgx errors from paths that
		// do not map them in the domain layer. Map them here so an outage is a
		// 503, never a 500.
		mapped := scheduling.MapPGError(err)
		switch {
		case errors.Is(mapped, scheduling.ErrUnavailable),
			errors.Is(mapped, scheduling.ErrLockTimeout),
			errors.Is(mapped, scheduling.ErrRetry):
			return apperr.Unavailable("temporarily unavailable; retry")
		case errors.Is(mapped, scheduling.ErrConflict):
			return apperr.New(apperr.CodeBookingConflict, http.StatusConflict, "time slot no longer available")
		}
		return apperr.From(err)
	}
}

func (s *Server) writeNoContent(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}

// --- auth middleware -------------------------------------------------------

func (s *Server) requireSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.sessions == nil {
			s.fail(w, r, apperr.Unauthorized("authentication required"))
			return
		}
		cookie, err := r.Cookie(sessionCookie)
		if err != nil {
			s.fail(w, r, apperr.Unauthorized("authentication required"))
			return
		}
		sess, err := s.sessions.Validate(r.Context(), cookie.Value)
		if err != nil {
			s.fail(w, r, apperr.Unauthorized("authentication required"))
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), sessionKey, sess)))
	})
}

func (s *Server) csrf(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			next.ServeHTTP(w, r)
			return
		}
		sess := sessionFrom(r.Context())
		header := r.Header.Get("X-CSRF-Token")
		cookie, err := r.Cookie(csrfCookie)
		if sess == nil || err != nil || !sess.ValidCSRF(header, cookie.Value) {
			s.fail(w, r, apperr.Forbidden("invalid CSRF token"))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) requirePermission(action authz.Action, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sess := sessionFrom(r.Context())
		if sess == nil {
			s.fail(w, r, apperr.Unauthorized("authentication required"))
			return
		}
		if !principalFrom(sess).Can(action) {
			s.fail(w, r, apperr.Forbidden("forbidden"))
			return
		}
		next.ServeHTTP(w, r)
	})
}

// --- cookies ---------------------------------------------------------------

func (s *Server) setAuthCookies(w http.ResponseWriter, res *identity.LoginResult) {
	maxAge := int(s.cfg.SessionTTL.Seconds())
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: res.SessionToken, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: s.cfg.CookieSecure, SameSite: http.SameSiteLaxMode,
	})
	http.SetCookie(w, &http.Cookie{
		Name: csrfCookie, Value: res.CSRFToken, Path: "/", MaxAge: maxAge,
		HttpOnly: false, Secure: s.cfg.CookieSecure, SameSite: http.SameSiteLaxMode,
	})
}

func (s *Server) clearAuthCookies(w http.ResponseWriter) {
	for _, name := range []string{sessionCookie, csrfCookie} {
		http.SetCookie(w, &http.Cookie{
			Name: name, Value: "", Path: "/", MaxAge: -1,
			HttpOnly: name == sessionCookie, Secure: s.cfg.CookieSecure, SameSite: http.SameSiteLaxMode,
		})
	}
}
