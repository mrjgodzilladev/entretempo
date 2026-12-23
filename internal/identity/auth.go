package identity

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrRateLimited        = errors.New("rate limited")
	ErrInvalidResetToken  = errors.New("invalid reset token")
	ErrEmailInUse         = errors.New("email already in use")
	ErrForbidden          = errors.New("forbidden")
	ErrInvalidInput       = errors.New("invalid input")
)

// MinPasswordLength is the minimum accepted password length.
const MinPasswordLength = 12

// ResetNotifier delivers a password reset token through a local/fake channel.
// It must never log the token.
type ResetNotifier interface {
	PasswordReset(ctx context.Context, organizationID, userID int64, email, rawToken string) error
}

// User is a team account.
type User struct {
	ID             int64
	OrganizationID int64
	Email          string
	PasswordHash   string
	Role           string
	Status         string
}

// LoginResult carries the raw tokens returned once to the client. When MFA is
// enabled, no session is created: only a short-lived challenge is returned.
type LoginResult struct {
	SessionToken string
	CSRFToken    string
	Session      *Session
	MFARequired  bool
	MFAChallenge string
}

// AuthOption configures optional AuthService capabilities.
type AuthOption func(*AuthService)

// WithMFAKey enables MFA with a single 32-byte AES key.
func WithMFAKey(key []byte) AuthOption {
	return WithMFAKeys([][]byte{key})
}

// WithMFAKeys enables MFA and key rotation: the first key encrypts new data,
// later keys are only tried for decryption and are rotated on use.
func WithMFAKeys(keys [][]byte) AuthOption {
	return func(a *AuthService) { a.mfaKeys = keys }
}

// AuthService implements login, sessions, password changes and reset.
type AuthService struct {
	pool     *pgxpool.Pool
	sessions *SessionService
	limiter  RateLimiter
	reset    ResetNotifier
	now      func() time.Time
	mfaKeys  [][]byte
}

// NewAuthService builds an AuthService.
func NewAuthService(pool *pgxpool.Pool, sessions *SessionService, limiter RateLimiter, reset ResetNotifier, opts ...AuthOption) *AuthService {
	a := &AuthService{pool: pool, sessions: sessions, limiter: limiter, reset: reset, now: time.Now}
	for _, opt := range opts {
		opt(a)
	}
	return a
}

// ValidatePassword applies the minimum policy.
func ValidatePassword(pw string) error {
	if len(pw) < MinPasswordLength {
		return fmt.Errorf("%w: password must have at least %d characters", ErrInvalidInput, MinPasswordLength)
	}
	return nil
}

// ValidateEmail parses an email address.
func ValidateEmail(email string) error {
	if _, err := mail.ParseAddress(email); err != nil {
		return fmt.Errorf("%w: invalid email", ErrInvalidInput)
	}
	return nil
}

// Login authenticates and creates a session. Failures are indistinguishable.
func (a *AuthService) Login(ctx context.Context, email, password, ip, userAgent string) (*LoginResult, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if !a.limiter.Allow(ctx, "login:ip:"+ip) {
		return nil, ErrRateLimited
	}
	if !a.limiter.Allow(ctx, "login:email:"+email) {
		return nil, ErrRateLimited
	}

	var u User
	var locked *time.Time
	var mfaEnabled bool
	err := a.pool.QueryRow(ctx, `
		SELECT id, organization_id, email, password_hash, role, status, locked_until, mfa_enabled
		  FROM app_user WHERE email = $1`, email).
		Scan(&u.ID, &u.OrganizationID, &u.Email, &u.PasswordHash, &u.Role, &u.Status, &locked, &mfaEnabled)
	if errors.Is(err, pgx.ErrNoRows) {
		_, _ = VerifyPassword(password, dummyHash) // flat timing
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, fmt.Errorf("login lookup: %w", err)
	}
	if u.Status != "active" || (locked != nil && locked.After(a.now())) {
		_, _ = VerifyPassword(password, u.PasswordHash)
		return nil, ErrInvalidCredentials
	}
	ok, err := VerifyPassword(password, u.PasswordHash)
	if err != nil {
		return nil, err
	}
	if !ok {
		_, _ = a.pool.Exec(ctx, `
			UPDATE app_user
			   SET failed_login_count = failed_login_count + 1,
			       locked_until = CASE WHEN failed_login_count + 1 >= 5
			                           THEN now() + interval '15 minutes' ELSE locked_until END
			 WHERE id = $1`, u.ID)
		return nil, ErrInvalidCredentials
	}
	_, _ = a.pool.Exec(ctx, `UPDATE app_user SET failed_login_count = 0, locked_until = NULL WHERE id = $1`, u.ID)

	if mfaEnabled {
		if len(a.mfaKeys) == 0 {
			return nil, ErrMFAUnavailable
		}
		challenge, hash, err := newToken()
		if err != nil {
			return nil, err
		}
		if _, err := a.pool.Exec(ctx, `DELETE FROM mfa_challenge WHERE user_id=$1 AND expires_at < now()`, u.ID); err != nil {
			return nil, fmt.Errorf("prune mfa challenge: %w", err)
		}
		if _, err := a.pool.Exec(ctx, `INSERT INTO mfa_challenge(token_hash, user_id, expires_at)
			VALUES ($1, $2, now() + interval '5 minutes')`, hash, u.ID); err != nil {
			return nil, fmt.Errorf("create mfa challenge: %w", err)
		}
		return &LoginResult{MFARequired: true, MFAChallenge: challenge}, nil
	}

	raw, csrf, sess, err := a.sessions.Create(ctx, u.ID, ip, userAgent)
	if err != nil {
		return nil, err
	}
	sess.OrganizationID = u.OrganizationID
	sess.Role = u.Role
	sess.Email = u.Email
	return &LoginResult{SessionToken: raw, CSRFToken: csrf, Session: sess}, nil
}

// Logout revokes the session of the raw token.
func (a *AuthService) Logout(ctx context.Context, raw string) error {
	return a.sessions.RevokeByToken(ctx, raw)
}

// CreateUser creates a team account in the actor's organization (admin only).
func (a *AuthService) CreateUser(ctx context.Context, actor *Session, email, password, role string) (int64, error) {
	if actor.Role != "admin" {
		return 0, ErrForbidden
	}
	email = strings.ToLower(strings.TrimSpace(email))
	if err := ValidateEmail(email); err != nil {
		return 0, err
	}
	if err := ValidatePassword(password); err != nil {
		return 0, err
	}
	if role != "admin" && role != "professional" && role != "reception" {
		return 0, fmt.Errorf("%w: invalid role", ErrInvalidInput)
	}
	hash, err := HashPassword(password)
	if err != nil {
		return 0, err
	}
	var id int64
	err = a.pool.QueryRow(ctx, `
		INSERT INTO app_user(organization_id, email, password_hash, role)
		VALUES ($1, $2, $3, $4) RETURNING id`,
		actor.OrganizationID, email, hash, role).Scan(&id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return 0, ErrEmailInUse
		}
		return 0, fmt.Errorf("create user: %w", err)
	}
	return id, nil
}

// UpdateRole changes a user's role inside the actor's organization and revokes
// that user's sessions.
func (a *AuthService) UpdateRole(ctx context.Context, actor *Session, userID int64, role string) error {
	if actor.Role != "admin" {
		return ErrForbidden
	}
	if role != "admin" && role != "professional" && role != "reception" {
		return fmt.Errorf("%w: invalid role", ErrInvalidInput)
	}
	tag, err := a.pool.Exec(ctx, `
		UPDATE app_user SET role = $1, updated_at = now()
		 WHERE id = $2 AND organization_id = $3`, role, userID, actor.OrganizationID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return a.sessions.RevokeAllForUser(ctx, userID, nil)
}

// SetStatus enables or disables an account in the actor's organization.
func (a *AuthService) SetStatus(ctx context.Context, actor *Session, userID int64, status string) error {
	if actor.Role != "admin" {
		return ErrForbidden
	}
	if status != "active" && status != "disabled" {
		return fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}
	tag, err := a.pool.Exec(ctx, `
		UPDATE app_user SET status = $1, updated_at = now()
		 WHERE id = $2 AND organization_id = $3`, status, userID, actor.OrganizationID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	if status == "disabled" {
		return a.sessions.RevokeAllForUser(ctx, userID, nil)
	}
	return nil
}

// ChangePassword verifies the current password and revokes other sessions.
func (a *AuthService) ChangePassword(ctx context.Context, sess *Session, current, next string) error {
	if err := ValidatePassword(next); err != nil {
		return err
	}
	var hash string
	if err := a.pool.QueryRow(ctx, `SELECT password_hash FROM app_user WHERE id = $1`, sess.UserID).Scan(&hash); err != nil {
		return err
	}
	ok, err := VerifyPassword(current, hash)
	if err != nil {
		return err
	}
	if !ok {
		return ErrInvalidCredentials
	}
	newHash, err := HashPassword(next)
	if err != nil {
		return err
	}
	if _, err := a.pool.Exec(ctx, `
		UPDATE app_user SET password_hash = $1, password_changed_at = now(), updated_at = now()
		 WHERE id = $2`, newHash, sess.UserID); err != nil {
		return err
	}
	return a.sessions.RevokeAllForUser(ctx, sess.UserID, &sess.ID)
}

// RequestPasswordReset stores a hashed token and notifies through the fake
// channel. It never reveals whether the email exists.
func (a *AuthService) RequestPasswordReset(ctx context.Context, email, ip string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	if !a.limiter.Allow(ctx, "reset:ip:"+ip) {
		return ErrRateLimited
	}
	if !a.limiter.Allow(ctx, "reset:email:"+email) {
		return ErrRateLimited
	}
	var userID, orgID int64
	err := a.pool.QueryRow(ctx, `SELECT id, organization_id FROM app_user WHERE email = $1 AND status = 'active'`, email).Scan(&userID, &orgID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil // generic
	}
	if err != nil {
		return err
	}
	raw, hash, err := newToken()
	if err != nil {
		return err
	}
	if _, err := a.pool.Exec(ctx, `
		INSERT INTO password_reset_token(user_id, token_hash, expires_at)
		VALUES ($1, $2, now() + interval '30 minutes')`, userID, hash); err != nil {
		return err
	}
	if a.reset != nil {
		if err := a.reset.PasswordReset(ctx, orgID, userID, email, raw); err != nil {
			return err
		}
	}
	return nil
}

// ConfirmPasswordReset consumes a reset token and revokes all sessions.
func (a *AuthService) ConfirmPasswordReset(ctx context.Context, raw, next string) error {
	if err := ValidatePassword(next); err != nil {
		return err
	}
	hash := HashToken(raw)
	tx, err := a.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var tokenID, userID int64
	err = tx.QueryRow(ctx, `
		SELECT id, user_id FROM password_reset_token
		 WHERE token_hash = $1 AND used_at IS NULL AND expires_at > now()
		 FOR UPDATE`, hash).Scan(&tokenID, &userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrInvalidResetToken
	}
	if err != nil {
		return err
	}
	newHash, err := HashPassword(next)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE app_user SET password_hash = $1, password_changed_at = now(), updated_at = now()
		 WHERE id = $2`, newHash, userID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE password_reset_token SET used_at = now() WHERE id = $1`, tokenID); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	return a.sessions.RevokeAllForUser(ctx, userID, nil)
}
