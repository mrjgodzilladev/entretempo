package identity

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestMFAEnrollmentLoginRecoveryAndDisable(t *testing.T) {
	f := setupAuth(t)
	ctx := context.Background()
	key := bytes.Repeat([]byte{9}, 32)
	f.auth = NewAuthService(f.app, f.sessions, NewLimiter(1000, time.Minute), f.notifier, WithMFAKey(key))
	clock := time.Now().Truncate(mfaStep)
	f.auth.now = func() time.Time { return clock }
	const password = "Correct-Horse-Battery-1"

	login, err := f.auth.Login(ctx, "admin1@example.test", password, "10.1.0.1", "ua")
	if err != nil || login.SessionToken == "" {
		t.Fatalf("initial login: %+v err=%v", login, err)
	}
	sess, err := f.sessions.Validate(ctx, login.SessionToken)
	if err != nil {
		t.Fatal(err)
	}

	if enabled, _, err := f.auth.MFAStatus(ctx, sess); err != nil || enabled {
		t.Fatalf("status before: enabled=%v err=%v", enabled, err)
	}
	secret, uri, err := f.auth.EnrollMFA(ctx, sess)
	if err != nil {
		t.Fatalf("enroll: %v", err)
	}
	if !strings.HasPrefix(uri, "otpauth://totp/") || !strings.Contains(uri, secret) {
		t.Fatalf("otpauth URI: %s", uri)
	}
	rawSecret, err := b32.DecodeString(secret)
	if err != nil {
		t.Fatal(err)
	}
	codeAt := func(step int) string { return hotp(rawSecret, totpCounter(clock)+int64(step), mfaDigits) }

	if _, err := f.auth.ActivateMFA(ctx, sess, "abcdef"); !errors.Is(err, ErrInvalidMFACode) {
		t.Fatalf("wrong activation code: %v", err)
	}
	recovery, err := f.auth.ActivateMFA(ctx, sess, codeAt(0))
	if err != nil || len(recovery) != mfaRecoveryCodes {
		t.Fatalf("activate: %d codes err=%v", len(recovery), err)
	}
	if enabled, remaining, err := f.auth.MFAStatus(ctx, sess); err != nil || !enabled || remaining != mfaRecoveryCodes {
		t.Fatalf("status after: enabled=%v remaining=%d err=%v", enabled, remaining, err)
	}

	// Password alone no longer creates a session.
	challenge, err := f.auth.Login(ctx, "admin1@example.test", password, "10.1.0.2", "ua")
	if err != nil || !challenge.MFARequired || challenge.MFAChallenge == "" || challenge.SessionToken != "" {
		t.Fatalf("mfa login: %+v err=%v", challenge, err)
	}
	// Replay of the activation step is rejected.
	if _, err := f.auth.VerifyMFA(ctx, challenge.MFAChallenge, codeAt(0), "10.1.0.2", "ua"); !errors.Is(err, ErrInvalidMFACode) {
		t.Fatalf("replay: %v", err)
	}
	// A recovery code works once.
	verified, err := f.auth.VerifyMFA(ctx, challenge.MFAChallenge, recovery[0], "10.1.0.2", "ua")
	if err != nil || verified.SessionToken == "" {
		t.Fatalf("recovery verify: %+v err=%v", verified, err)
	}
	challenge2, err := f.auth.Login(ctx, "admin1@example.test", password, "10.1.0.3", "ua")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.auth.VerifyMFA(ctx, challenge2.MFAChallenge, recovery[0], "10.1.0.3", "ua"); !errors.Is(err, ErrInvalidMFACode) {
		t.Fatalf("reused recovery code: %v", err)
	}
	// Next TOTP step succeeds on the same challenge.
	clock = clock.Add(mfaStep)
	if _, err := f.auth.VerifyMFA(ctx, challenge2.MFAChallenge, codeAt(0), "10.1.0.3", "ua"); err != nil {
		t.Fatalf("next step verify: %v", err)
	}

	// Regenerate recovery codes, then disable.
	clock = clock.Add(mfaStep)
	newCodes, err := f.auth.RegenerateRecoveryCodes(ctx, sess, password, codeAt(0))
	if err != nil || len(newCodes) != mfaRecoveryCodes {
		t.Fatalf("regenerate: %d err=%v", len(newCodes), err)
	}
	clock = clock.Add(mfaStep)
	if err := f.auth.DisableMFA(ctx, sess, password, codeAt(0)); err != nil {
		t.Fatalf("disable: %v", err)
	}
	final, err := f.auth.Login(ctx, "admin1@example.test", password, "10.1.0.4", "ua")
	if err != nil || final.MFARequired || final.SessionToken == "" {
		t.Fatalf("login after disable: %+v err=%v", final, err)
	}
}

func TestMFAKeyRotationIntegration(t *testing.T) {
	f := setupAuth(t)
	ctx := context.Background()
	key1 := bytes.Repeat([]byte{1}, 32)
	key2 := bytes.Repeat([]byte{2}, 32)
	f.auth = NewAuthService(f.app, f.sessions, NewLimiter(1000, time.Minute), f.notifier, WithMFAKey(key1))
	clock := time.Now().Truncate(mfaStep)
	f.auth.now = func() time.Time { return clock }
	const password = "Correct-Horse-Battery-1"

	login, err := f.auth.Login(ctx, "admin1@example.test", password, "10.3.0.1", "ua")
	if err != nil {
		t.Fatal(err)
	}
	sess, _ := f.sessions.Validate(ctx, login.SessionToken)
	secret, _, err := f.auth.EnrollMFA(ctx, sess)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := b32.DecodeString(secret)
	if _, err := f.auth.ActivateMFA(ctx, sess, hotp(raw, totpCounter(clock), mfaDigits)); err != nil {
		t.Fatal(err)
	}

	// Restart with the new key first and the old key as a fallback.
	f.auth = NewAuthService(f.app, f.sessions, NewLimiter(1000, time.Minute), f.notifier, WithMFAKeys([][]byte{key2, key1}))
	f.auth.now = func() time.Time { return clock }
	challenge, err := f.auth.Login(ctx, "admin1@example.test", password, "10.3.0.2", "ua")
	if err != nil || !challenge.MFARequired {
		t.Fatalf("challenge: %+v err=%v", challenge, err)
	}
	clock = clock.Add(mfaStep)
	if _, err := f.auth.VerifyMFA(ctx, challenge.MFAChallenge, hotp(raw, totpCounter(clock), mfaDigits), "10.3.0.2", "ua"); err != nil {
		t.Fatalf("verify with fallback key: %v", err)
	}
	var enc []byte
	if err := f.owner.QueryRow(ctx, `SELECT mfa_secret_enc FROM app_user WHERE id=1`).Scan(&enc); err != nil {
		t.Fatal(err)
	}
	if _, err := decryptMFA(key2, enc); err != nil {
		t.Fatalf("secret was not rotated to the current key: %v", err)
	}

	// Operator rotation: user 2 gets an old-key secret.
	other, _ := encryptMFA(key1, []byte("another-secret"))
	if _, err := f.owner.Exec(ctx, `UPDATE app_user SET mfa_secret_enc=$1 WHERE id=2`, other); err != nil {
		t.Fatal(err)
	}
	rotated, failed, err := RotateMFAKeys(ctx, f.owner, [][]byte{key2, key1})
	if err != nil || rotated != 2 || failed != 0 {
		t.Fatalf("rotate: rotated=%d failed=%d err=%v", rotated, failed, err)
	}
	rotated, failed, err = RotateMFAKeys(ctx, f.owner, [][]byte{bytes.Repeat([]byte{9}, 32)})
	if err != nil || rotated != 0 || failed != 2 {
		t.Fatalf("wrong key: rotated=%d failed=%d err=%v", rotated, failed, err)
	}
}

func TestMFAUnavailableWithoutKeyAndAttemptLimit(t *testing.T) {
	f := setupAuth(t)
	ctx := context.Background()
	if _, _, err := f.auth.EnrollMFA(ctx, &Session{UserID: 1, OrganizationID: 1, Email: "admin1@example.test"}); !errors.Is(err, ErrMFAUnavailable) {
		t.Fatalf("enroll without key: %v", err)
	}

	key := bytes.Repeat([]byte{3}, 32)
	f.auth = NewAuthService(f.app, f.sessions, NewLimiter(1000, time.Minute), f.notifier, WithMFAKey(key))
	clock := time.Now().Truncate(mfaStep)
	f.auth.now = func() time.Time { return clock }
	login, err := f.auth.Login(ctx, "admin1@example.test", "Correct-Horse-Battery-1", "10.2.0.1", "ua")
	if err != nil {
		t.Fatal(err)
	}
	sess, _ := f.sessions.Validate(ctx, login.SessionToken)
	secret, _, err := f.auth.EnrollMFA(ctx, sess)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := b32.DecodeString(secret)
	if _, err := f.auth.ActivateMFA(ctx, sess, hotp(raw, totpCounter(clock), mfaDigits)); err != nil {
		t.Fatal(err)
	}
	ch, err := f.auth.Login(ctx, "admin1@example.test", "Correct-Horse-Battery-1", "10.2.0.2", "ua")
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < mfaMaxAttempts; i++ {
		if _, err := f.auth.VerifyMFA(ctx, ch.MFAChallenge, "abcdef", "10.2.0.2", "ua"); !errors.Is(err, ErrInvalidMFACode) {
			t.Fatalf("attempt %d: %v", i, err)
		}
	}
	if _, err := f.auth.VerifyMFA(ctx, ch.MFAChallenge, hotp(raw, totpCounter(clock)+1, mfaDigits), "10.2.0.2", "ua"); !errors.Is(err, ErrInvalidMFACode) {
		t.Fatalf("challenge survived the attempt limit: %v", err)
	}
}
