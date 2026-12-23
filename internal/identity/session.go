package identity

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrInvalidSession is returned for missing, expired or revoked sessions.
var ErrInvalidSession = errors.New("invalid session")

// Session is the authenticated context derived from a session token.
type Session struct {
	ID             int64
	UserID         int64
	OrganizationID int64
	Role           string
	Email          string
	ProviderID     *int64
	CSRFTokenHash  []byte
	IdleExpiresAt  time.Time
}

// SessionService creates, validates and revokes opaque server-side sessions.
type SessionService struct {
	pool *pgxpool.Pool
	ttl  time.Duration
	idle time.Duration
	now  func() time.Time
}

// NewSessionService builds a SessionService.
func NewSessionService(pool *pgxpool.Pool, ttl, idle time.Duration) *SessionService {
	return &SessionService{pool: pool, ttl: ttl, idle: idle, now: time.Now}
}

// HashToken returns the SHA-256 of a bearer token. Tokens are never stored raw.
func HashToken(raw string) []byte {
	sum := sha256.Sum256([]byte(raw))
	return sum[:]
}

func newToken() (raw string, hash []byte, err error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", nil, err
	}
	raw = base64.RawURLEncoding.EncodeToString(buf)
	return raw, HashToken(raw), nil
}

// Create starts a session and returns the raw session token and raw CSRF token.
// Only their hashes are persisted.
func (s *SessionService) Create(ctx context.Context, userID int64, ip, userAgent string) (string, string, *Session, error) {
	raw, hash, err := newToken()
	if err != nil {
		return "", "", nil, err
	}
	csrfRaw, csrfHash, err := newToken()
	if err != nil {
		return "", "", nil, err
	}
	now := s.now()
	absolute := now.Add(s.ttl)
	idle := now.Add(s.idle)

	var sess Session
	var ipArg any
	if ip != "" {
		ipArg = ip
	}
	var uaArg any
	if userAgent != "" {
		uaArg = userAgent
	}
	err = s.pool.QueryRow(ctx, `
		INSERT INTO session(user_id, token_hash, csrf_hash, absolute_expires_at, idle_expires_at, ip, user_agent)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id`,
		userID, hash, csrfHash, absolute, idle, ipArg, uaArg).Scan(&sess.ID)
	if err != nil {
		return "", "", nil, fmt.Errorf("create session: %w", err)
	}
	sess.UserID = userID
	sess.CSRFTokenHash = csrfHash
	sess.IdleExpiresAt = idle
	return raw, csrfRaw, &sess, nil
}

// Validate atomically checks and touches a session token.
func (s *SessionService) Validate(ctx context.Context, raw string) (*Session, error) {
	if raw == "" {
		return nil, ErrInvalidSession
	}
	now := s.now()
	idle := now.Add(s.idle)
	var sess Session
	var status string
	var providerID *int64
	err := s.pool.QueryRow(ctx, `
		WITH touched AS (
			UPDATE session
			   SET last_seen_at = $2, idle_expires_at = $3
			 WHERE token_hash = $1
			   AND revoked_at IS NULL
			   AND absolute_expires_at > $2
			   AND idle_expires_at > $2
			RETURNING id, user_id, csrf_hash, idle_expires_at
		)
		SELECT t.id, t.user_id, t.csrf_hash, t.idle_expires_at,
		       u.organization_id, u.role, u.email, u.status,
		       (SELECT p.id FROM professional p WHERE p.user_id = u.id LIMIT 1)
		  FROM touched t JOIN app_user u ON u.id = t.user_id`,
		HashToken(raw), now, idle).
		Scan(&sess.ID, &sess.UserID, &sess.CSRFTokenHash, &sess.IdleExpiresAt,
			&sess.OrganizationID, &sess.Role, &sess.Email, &status, &providerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrInvalidSession
	}
	if err != nil {
		return nil, fmt.Errorf("validate session: %w", err)
	}
	if status != "active" {
		return nil, ErrInvalidSession
	}
	sess.ProviderID = providerID
	return &sess, nil
}

// ValidCSRF checks the double-submit cookie and the server-side hash.
func (s *Session) ValidCSRF(header, cookie string) bool {
	if header == "" || cookie == "" {
		return false
	}
	if subtle.ConstantTimeCompare([]byte(header), []byte(cookie)) != 1 {
		return false
	}
	return subtle.ConstantTimeCompare(HashToken(header), s.CSRFTokenHash) == 1
}

// RevokeByToken revokes the session identified by a raw token.
func (s *SessionService) RevokeByToken(ctx context.Context, raw string) error {
	_, err := s.pool.Exec(ctx, `UPDATE session SET revoked_at = now() WHERE token_hash = $1 AND revoked_at IS NULL`, HashToken(raw))
	return err
}

// Revoke revokes one session by id.
func (s *SessionService) Revoke(ctx context.Context, sessionID int64) error {
	_, err := s.pool.Exec(ctx, `UPDATE session SET revoked_at = now() WHERE id = $1 AND revoked_at IS NULL`, sessionID)
	return err
}

// RevokeAllForUser revokes every active session, optionally except one.
func (s *SessionService) RevokeAllForUser(ctx context.Context, userID int64, exceptSessionID *int64) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE session SET revoked_at = now()
		 WHERE user_id = $1 AND revoked_at IS NULL
		   AND ($2::bigint IS NULL OR id <> $2)`, userID, exceptSessionID)
	return err
}
