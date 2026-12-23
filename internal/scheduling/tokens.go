package scheduling

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

// ErrInvalidToken is returned for unknown, expired, revoked or wrong-scope links.
var ErrInvalidToken = errors.New("invalid or expired token")

// TokenScopeManage allows viewing, cancelling and rescheduling.
const TokenScopeManage = "manage"

type tokenRow struct {
	ID        int64
	BookingID int64
	Scope     string
	ExpiresAt time.Time
}

func newBookingToken() (string, []byte, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", nil, err
	}
	raw := base64.RawURLEncoding.EncodeToString(buf)
	sum := sha256.Sum256([]byte(raw))
	return raw, sum[:], nil
}

func hashBookingToken(raw string) []byte {
	sum := sha256.Sum256([]byte(raw))
	return sum[:]
}

func createBookingToken(ctx context.Context, tx pgx.Tx, orgID, bookingID int64, scope string, expires time.Time) (string, error) {
	raw, hash, err := newBookingToken()
	if err != nil {
		return "", err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO booking_token(organization_id, booking_id, token_hash, scope, expires_at)
		VALUES ($1,$2,$3,$4,$5)`, orgID, bookingID, hash, scope, expires)
	if err != nil {
		return "", err
	}
	return raw, nil
}

func validateBookingToken(ctx context.Context, tx pgx.Tx, orgID, bookingID int64, raw, scope string) (*tokenRow, error) {
	if raw == "" {
		return nil, ErrInvalidToken
	}
	var t tokenRow
	err := tx.QueryRow(ctx, `
		SELECT id, booking_id, scope, expires_at
		  FROM booking_token
		 WHERE token_hash = $1 AND organization_id = $2 AND booking_id = $3
		   AND revoked_at IS NULL AND used_at IS NULL AND expires_at > now()
		 FOR SHARE`, hashBookingToken(raw), orgID, bookingID).
		Scan(&t.ID, &t.BookingID, &t.Scope, &t.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrInvalidToken
	}
	if err != nil {
		return nil, err
	}
	if t.Scope != scope && t.Scope != TokenScopeManage {
		return nil, ErrInvalidToken
	}
	return &t, nil
}

func revokeBookingTokens(ctx context.Context, tx pgx.Tx, bookingID int64, used bool) error {
	_, err := tx.Exec(ctx, `
		UPDATE booking_token
		   SET revoked_at = now(),
		       used_at = CASE WHEN $2 THEN now() ELSE used_at END
		 WHERE booking_id = $1 AND revoked_at IS NULL`, bookingID, used)
	return err
}
