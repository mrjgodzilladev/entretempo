package identity

// Experimental TOTP MFA (RFC 6238) with hashed one-time recovery codes.

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"appointmenthub.local/app/internal/audit"
)

var (
	ErrMFAUnavailable    = errors.New("mfa unavailable")
	ErrInvalidMFACode    = errors.New("invalid mfa code")
	ErrMFAAlreadyEnabled = errors.New("mfa already enabled")
	ErrMFANotEnabled     = errors.New("mfa not enabled")
)

const (
	mfaStep          = 30 * time.Second
	mfaDigits        = 6
	mfaSkew          = 1
	mfaMaxAttempts   = 5
	mfaRecoveryCodes = 10
	mfaRecoveryBytes = 10 // 80 bits → 16 base32 chars
	mfaIssuer        = "Entretempo"
	mfaSecretBytes   = 20
)

var b32 = base32.StdEncoding.WithPadding(base32.NoPadding)

// --- TOTP ------------------------------------------------------------------

func pow10(n int) int {
	v := 1
	for i := 0; i < n; i++ {
		v *= 10
	}
	return v
}

func hotp(secret []byte, counter int64, digits int) string {
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], uint64(counter))
	mac := hmac.New(sha1.New, secret)
	mac.Write(buf[:])
	sum := mac.Sum(nil)
	off := sum[len(sum)-1] & 0x0f
	bin := (int(sum[off])&0x7f)<<24 | int(sum[off+1])<<16 | int(sum[off+2])<<8 | int(sum[off+3])
	return fmt.Sprintf("%0*d", digits, bin%pow10(digits))
}

func totpCounter(t time.Time) int64 { return t.Unix() / int64(mfaStep/time.Second) }

func digitsOnly(s string, n int) bool {
	if len(s) != n {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// verifyTOTP accepts the current step and one step of skew. It returns the
// matched counter so callers can reject replays.
func verifyTOTP(secret []byte, code string, now time.Time) (int64, bool) {
	if !digitsOnly(code, mfaDigits) {
		return 0, false
	}
	center := totpCounter(now)
	for offset := int64(-mfaSkew); offset <= mfaSkew; offset++ {
		counter := center + offset
		if counter < 0 {
			continue
		}
		if subtle.ConstantTimeCompare([]byte(hotp(secret, counter, mfaDigits)), []byte(code)) == 1 {
			return counter, true
		}
	}
	return 0, false
}

func generateTOTPSecret() (raw []byte, encoded string, err error) {
	raw = make([]byte, mfaSecretBytes)
	if _, err := rand.Read(raw); err != nil {
		return nil, "", err
	}
	return raw, b32.EncodeToString(raw), nil
}

// --- secret encryption -----------------------------------------------------

func encryptMFA(key, plain []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return append(nonce, gcm.Seal(nil, nonce, plain, nil)...), nil
}

func decryptMFA(key, encrypted []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(encrypted) < gcm.NonceSize() {
		return nil, ErrInvalidMFACode
	}
	nonce, payload := encrypted[:gcm.NonceSize()], encrypted[gcm.NonceSize():]
	return gcm.Open(nil, nonce, payload, nil)
}

// --- recovery codes --------------------------------------------------------

func normalizeRecoveryCode(s string) string {
	s = strings.ToUpper(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, "-", "")
	s = strings.ReplaceAll(s, " ", "")
	return s
}

func generateRecoveryCodes() (plain []string, hashes [][]byte, err error) {
	for i := 0; i < mfaRecoveryCodes; i++ {
		buf := make([]byte, mfaRecoveryBytes)
		if _, err := rand.Read(buf); err != nil {
			return nil, nil, err
		}
		raw := b32.EncodeToString(buf)
		plain = append(plain, raw[0:4]+"-"+raw[4:8]+"-"+raw[8:12]+"-"+raw[12:16])
		sum := sha256.Sum256([]byte(normalizeRecoveryCode(plain[i])))
		hashes = append(hashes, sum[:])
	}
	return plain, hashes, nil
}

// --- shared helpers --------------------------------------------------------

func (a *AuthService) mfaReady() bool { return len(a.mfaKeys) > 0 }

// decryptMFAWithKeys tries keys in order and reports which one worked.
func decryptMFAWithKeys(keys [][]byte, encrypted []byte) ([]byte, int, error) {
	for i, key := range keys {
		if plain, err := decryptMFA(key, encrypted); err == nil {
			return plain, i, nil
		}
	}
	return nil, 0, ErrInvalidMFACode
}

// decryptAndMaybeRotate decrypts a user's TOTP secret. If it was encrypted with
// an older key, it is re-encrypted with the current key inside the transaction.
func (a *AuthService) decryptAndMaybeRotate(ctx context.Context, tx pgx.Tx, userID int64, encrypted []byte) ([]byte, error) {
	plain, keyIndex, err := decryptMFAWithKeys(a.mfaKeys, encrypted)
	if err != nil {
		return nil, err
	}
	if keyIndex > 0 {
		reencrypted, err := encryptMFA(a.mfaKeys[0], plain)
		if err != nil {
			return nil, err
		}
		if _, err := tx.Exec(ctx, `UPDATE app_user SET mfa_secret_enc=$2 WHERE id=$1`, userID, reencrypted); err != nil {
			return nil, err
		}
	}
	return plain, nil
}

// RotateMFAKeys re-encrypts every stored TOTP secret with keys[0]. Rows that no
// key can decrypt are counted as failed and left untouched.
func RotateMFAKeys(ctx context.Context, pool *pgxpool.Pool, keys [][]byte) (rotated, failed int, err error) {
	if len(keys) == 0 {
		return 0, 0, ErrMFAUnavailable
	}
	type row struct {
		id  int64
		enc []byte
	}
	var rows []row
	result, err := pool.Query(ctx, `SELECT id, mfa_secret_enc FROM app_user WHERE mfa_secret_enc IS NOT NULL ORDER BY id`)
	if err != nil {
		return 0, 0, err
	}
	for result.Next() {
		var r row
		if err := result.Scan(&r.id, &r.enc); err != nil {
			result.Close()
			return 0, 0, err
		}
		rows = append(rows, r)
	}
	result.Close()
	if err := result.Err(); err != nil {
		return 0, 0, err
	}
	for _, r := range rows {
		plain, _, err := decryptMFAWithKeys(keys, r.enc)
		if err != nil {
			failed++
			continue
		}
		reencrypted, err := encryptMFA(keys[0], plain)
		if err != nil {
			failed++
			continue
		}
		if _, err := pool.Exec(ctx, `UPDATE app_user SET mfa_secret_enc=$2 WHERE id=$1`, r.id, reencrypted); err != nil {
			failed++
			continue
		}
		rotated++
	}
	return rotated, failed, nil
}

func auditMFA(ctx context.Context, tx pgx.Tx, orgID, userID int64, action string, after map[string]any) error {
	if _, err := tx.Exec(ctx, `
		SELECT set_config('app.organization_id', $1, true),
		       set_config('app.user_role', 'admin', true),
		       set_config('app.provider_id', '', true)`, strconv.FormatInt(orgID, 10)); err != nil {
		return err
	}
	return audit.Record(ctx, tx, audit.Event{
		OrganizationID: orgID, ActorUserID: &userID, ActorKind: "user",
		Action: action, Entity: "app_user", EntityID: &userID, After: after,
	})
}

// consumeFactor accepts either a TOTP code or a recovery code inside tx.
// It returns the new TOTP counter (nil for recovery) and whether a recovery
// code was used.
func consumeFactor(ctx context.Context, tx pgx.Tx, userID int64, secret []byte, last *int64, code string, now time.Time) (*int64, bool, error) {
	if counter, ok := verifyTOTP(secret, code, now); ok {
		if last != nil && counter <= *last {
			return nil, false, ErrInvalidMFACode // replay
		}
		return &counter, false, nil
	}
	normalized := normalizeRecoveryCode(code)
	if len(normalized) < 12 {
		return nil, false, ErrInvalidMFACode
	}
	sum := sha256.Sum256([]byte(normalized))
	var id int64
	err := tx.QueryRow(ctx, `
		SELECT id FROM mfa_recovery_code
		 WHERE user_id=$1 AND code_hash=$2 AND used_at IS NULL
		 FOR UPDATE`, userID, sum[:]).Scan(&id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, false, ErrInvalidMFACode
		}
		return nil, false, err
	}
	if _, err := tx.Exec(ctx, `UPDATE mfa_recovery_code SET used_at=now() WHERE id=$1`, id); err != nil {
		return nil, false, err
	}
	return last, true, nil
}

// --- enrollment and management --------------------------------------------

// EnrollMFA creates a pending TOTP secret and returns it once with an otpauth
// URL. The secret is stored encrypted and is inactive until ActivateMFA.
func (a *AuthService) EnrollMFA(ctx context.Context, sess *Session) (secret, otpauthURL string, err error) {
	if sess == nil {
		return "", "", ErrInvalidSession
	}
	if !a.mfaReady() {
		return "", "", ErrMFAUnavailable
	}
	if !a.limiter.Allow(ctx, fmt.Sprintf("mfa:enroll:%d", sess.UserID)) {
		return "", "", ErrRateLimited
	}
	var enabled bool
	if err := a.pool.QueryRow(ctx, `SELECT mfa_enabled FROM app_user WHERE id=$1`, sess.UserID).Scan(&enabled); err != nil {
		return "", "", err
	}
	if enabled {
		return "", "", ErrMFAAlreadyEnabled
	}
	raw, encoded, err := generateTOTPSecret()
	if err != nil {
		return "", "", err
	}
	enc, err := encryptMFA(a.mfaKeys[0], raw)
	if err != nil {
		return "", "", err
	}
	if _, err := a.pool.Exec(ctx, `
		UPDATE app_user SET mfa_secret_enc=$2, mfa_enabled=false, mfa_last_counter=NULL, updated_at=now()
		 WHERE id=$1`, sess.UserID, enc); err != nil {
		return "", "", err
	}
	label := url.PathEscape(mfaIssuer + ":" + sess.Email)
	return encoded, fmt.Sprintf("otpauth://totp/%s?secret=%s&issuer=%s&algorithm=SHA1&digits=6&period=30",
		label, encoded, url.QueryEscape(mfaIssuer)), nil
}

// ActivateMFA verifies the first code, enables MFA and returns recovery codes
// exactly once. Only hashes are stored.
func (a *AuthService) ActivateMFA(ctx context.Context, sess *Session, code string) ([]string, error) {
	if sess == nil {
		return nil, ErrInvalidSession
	}
	if !a.mfaReady() {
		return nil, ErrMFAUnavailable
	}
	if !a.limiter.Allow(ctx, fmt.Sprintf("mfa:user:%d", sess.UserID)) {
		return nil, ErrRateLimited
	}
	tx, err := a.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var enabled bool
	var secretEnc []byte
	var last *int64
	if err := tx.QueryRow(ctx, `
		SELECT mfa_enabled, mfa_secret_enc, mfa_last_counter
		  FROM app_user WHERE id=$1 FOR UPDATE`, sess.UserID).
		Scan(&enabled, &secretEnc, &last); err != nil {
		return nil, err
	}
	if enabled {
		return nil, ErrMFAAlreadyEnabled
	}
	if secretEnc == nil {
		return nil, ErrMFANotEnabled
	}
	secret, err := a.decryptAndMaybeRotate(ctx, tx, sess.UserID, secretEnc)
	if err != nil {
		return nil, ErrInvalidMFACode
	}
	counter, ok := verifyTOTP(secret, code, a.now())
	if !ok || (last != nil && counter <= *last) {
		return nil, ErrInvalidMFACode
	}
	if _, err := tx.Exec(ctx, `
		UPDATE app_user SET mfa_enabled=true, mfa_last_counter=$2, mfa_activated_at=now(), updated_at=now()
		 WHERE id=$1`, sess.UserID, counter); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM mfa_recovery_code WHERE user_id=$1`, sess.UserID); err != nil {
		return nil, err
	}
	plain, hashes, err := generateRecoveryCodes()
	if err != nil {
		return nil, err
	}
	for _, h := range hashes {
		if _, err := tx.Exec(ctx, `INSERT INTO mfa_recovery_code(user_id, code_hash) VALUES ($1,$2)`, sess.UserID, h); err != nil {
			return nil, err
		}
	}
	if err := auditMFA(ctx, tx, sess.OrganizationID, sess.UserID, "mfa.activated", map[string]any{"recovery_codes": len(hashes)}); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return plain, nil
}

// MFAStatus reports whether MFA is enabled and how many recovery codes remain.
func (a *AuthService) MFAStatus(ctx context.Context, sess *Session) (enabled bool, recoveryRemaining int, err error) {
	if sess == nil {
		return false, 0, ErrInvalidSession
	}
	if err := a.pool.QueryRow(ctx, `SELECT mfa_enabled FROM app_user WHERE id=$1`, sess.UserID).Scan(&enabled); err != nil {
		return false, 0, err
	}
	if err := a.pool.QueryRow(ctx, `SELECT count(*) FROM mfa_recovery_code WHERE user_id=$1 AND used_at IS NULL`, sess.UserID).
		Scan(&recoveryRemaining); err != nil {
		return false, 0, err
	}
	return enabled, recoveryRemaining, nil
}

// reauthenticate verifies the password plus a TOTP or recovery code inside tx.
func (a *AuthService) reauthenticate(ctx context.Context, tx pgx.Tx, sess *Session, password, code string) (newCounter *int64, usedRecovery bool, err error) {
	var hash string
	var enabled bool
	var secretEnc []byte
	var last *int64
	if err := tx.QueryRow(ctx, `
		SELECT password_hash, mfa_enabled, mfa_secret_enc, mfa_last_counter
		  FROM app_user WHERE id=$1 FOR UPDATE`, sess.UserID).
		Scan(&hash, &enabled, &secretEnc, &last); err != nil {
		return nil, false, err
	}
	ok, err := VerifyPassword(password, hash)
	if err != nil {
		return nil, false, err
	}
	if !ok {
		return nil, false, ErrInvalidCredentials
	}
	if !enabled {
		return nil, false, ErrMFANotEnabled
	}
	if !a.mfaReady() || secretEnc == nil {
		return nil, false, ErrMFAUnavailable
	}
	secret, err := a.decryptAndMaybeRotate(ctx, tx, sess.UserID, secretEnc)
	if err != nil {
		return nil, false, ErrInvalidMFACode
	}
	return consumeFactor(ctx, tx, sess.UserID, secret, last, code, a.now())
}

// DisableMFA requires the password and a valid factor, clears MFA state and
// revokes the user's other sessions.
func (a *AuthService) DisableMFA(ctx context.Context, sess *Session, password, code string) error {
	if sess == nil {
		return ErrInvalidSession
	}
	if !a.mfaReady() {
		return ErrMFAUnavailable
	}
	if !a.limiter.Allow(ctx, fmt.Sprintf("mfa:user:%d", sess.UserID)) {
		return ErrRateLimited
	}
	tx, err := a.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, _, err := a.reauthenticate(ctx, tx, sess, password, code); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE app_user SET mfa_enabled=false, mfa_secret_enc=NULL, mfa_last_counter=NULL,
		                    mfa_activated_at=NULL, updated_at=now()
		 WHERE id=$1`, sess.UserID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM mfa_recovery_code WHERE user_id=$1`, sess.UserID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM mfa_challenge WHERE user_id=$1`, sess.UserID); err != nil {
		return err
	}
	if err := auditMFA(ctx, tx, sess.OrganizationID, sess.UserID, "mfa.disabled", nil); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	return a.sessions.RevokeAllForUser(ctx, sess.UserID, &sess.ID)
}

// RegenerateRecoveryCodes replaces all unused recovery codes after
// reauthentication and returns the new ones once.
func (a *AuthService) RegenerateRecoveryCodes(ctx context.Context, sess *Session, password, code string) ([]string, error) {
	if sess == nil {
		return nil, ErrInvalidSession
	}
	if !a.mfaReady() {
		return nil, ErrMFAUnavailable
	}
	if !a.limiter.Allow(ctx, fmt.Sprintf("mfa:user:%d", sess.UserID)) {
		return nil, ErrRateLimited
	}
	tx, err := a.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	counter, usedRecovery, err := a.reauthenticate(ctx, tx, sess, password, code)
	if err != nil {
		return nil, err
	}
	if counter != nil && !usedRecovery {
		if _, err := tx.Exec(ctx, `UPDATE app_user SET mfa_last_counter=$2 WHERE id=$1`, sess.UserID, *counter); err != nil {
			return nil, err
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM mfa_recovery_code WHERE user_id=$1`, sess.UserID); err != nil {
		return nil, err
	}
	plain, hashes, err := generateRecoveryCodes()
	if err != nil {
		return nil, err
	}
	for _, h := range hashes {
		if _, err := tx.Exec(ctx, `INSERT INTO mfa_recovery_code(user_id, code_hash) VALUES ($1,$2)`, sess.UserID, h); err != nil {
			return nil, err
		}
	}
	if err := auditMFA(ctx, tx, sess.OrganizationID, sess.UserID, "mfa.recovery_regenerated", map[string]any{"codes": len(hashes)}); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return plain, nil
}

// VerifyMFA consumes a login challenge and creates a session on success.
func (a *AuthService) VerifyMFA(ctx context.Context, challenge, code, ip, userAgent string) (*LoginResult, error) {
	if !a.mfaReady() {
		return nil, ErrMFAUnavailable
	}
	if challenge == "" {
		return nil, ErrInvalidMFACode
	}
	if !a.limiter.Allow(ctx, "mfa:ip:"+ip) {
		return nil, ErrRateLimited
	}
	now := a.now()
	tx, err := a.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var userID int64
	var attempts int
	var expires time.Time
	err = tx.QueryRow(ctx, `
		SELECT user_id, attempts, expires_at FROM mfa_challenge
		 WHERE token_hash=$1 FOR UPDATE`, HashToken(challenge)).Scan(&userID, &attempts, &expires)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrInvalidMFACode
		}
		return nil, err
	}
	if attempts >= mfaMaxAttempts || now.After(expires) {
		return nil, ErrInvalidMFACode
	}

	var email, role, status string
	var orgID int64
	var enabled bool
	var secretEnc []byte
	var last *int64
	if err := tx.QueryRow(ctx, `
		SELECT organization_id, email, role, status, mfa_enabled, mfa_secret_enc, mfa_last_counter
		  FROM app_user WHERE id=$1 FOR UPDATE`, userID).
		Scan(&orgID, &email, &role, &status, &enabled, &secretEnc, &last); err != nil {
		return nil, err
	}
	if status != "active" || !enabled || secretEnc == nil {
		return nil, ErrInvalidMFACode
	}
	secret, err := a.decryptAndMaybeRotate(ctx, tx, userID, secretEnc)
	if err != nil {
		return nil, ErrInvalidMFACode
	}
	counter, usedRecovery, err := consumeFactor(ctx, tx, userID, secret, last, code, now)
	if err != nil {
		if _, uerr := tx.Exec(ctx, `UPDATE mfa_challenge SET attempts=attempts+1 WHERE token_hash=$1`, HashToken(challenge)); uerr != nil {
			return nil, uerr
		}
		if cerr := tx.Commit(ctx); cerr != nil {
			return nil, cerr
		}
		return nil, err
	}
	if counter != nil && !usedRecovery {
		if _, err := tx.Exec(ctx, `UPDATE app_user SET mfa_last_counter=$2 WHERE id=$1`, userID, *counter); err != nil {
			return nil, err
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM mfa_challenge WHERE token_hash=$1`, HashToken(challenge)); err != nil {
		return nil, err
	}
	action := "mfa.verified"
	if usedRecovery {
		action = "mfa.recovery_used"
	}
	if err := auditMFA(ctx, tx, orgID, userID, action, nil); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	raw, csrf, sess, err := a.sessions.Create(ctx, userID, ip, userAgent)
	if err != nil {
		return nil, err
	}
	sess.OrganizationID = orgID
	sess.Role = role
	sess.Email = email
	return &LoginResult{SessionToken: raw, CSRFToken: csrf, Session: sess}, nil
}
