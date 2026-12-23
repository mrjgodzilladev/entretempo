package identity

import (
	"bytes"
	"testing"
	"time"
)

// RFC 6238 SHA-1 vectors (secret "12345678901234567890"), 8 digits.
func TestTOTPRFC6238Vectors(t *testing.T) {
	secret := []byte("12345678901234567890")
	vectors := []struct {
		unix int64
		want string
	}{
		{59, "94287082"},
		{1111111109, "07081804"},
		{1111111111, "14050471"},
		{1234567890, "89005924"},
		{2000000000, "69279037"},
		{20000000000, "65353130"},
	}
	for _, v := range vectors {
		now := time.Unix(v.unix, 0)
		if got := hotp(secret, totpCounter(now), 8); got != v.want {
			t.Errorf("T=%d: %s, want %s", v.unix, got, v.want)
		}
		if got, want6 := hotp(secret, totpCounter(now), 6), v.want[len(v.want)-6:]; got != want6 {
			t.Errorf("T=%d 6-digit: %s, want %s", v.unix, got, want6)
		}
	}
}

func TestVerifyTOTPSkewAndReplayCounter(t *testing.T) {
	secret := []byte("12345678901234567890")
	now := time.Unix(1700000000, 0)
	center := totpCounter(now)

	for _, offset := range []int64{-1, 0, 1} {
		code := hotp(secret, center+offset, 6)
		counter, ok := verifyTOTP(secret, code, now)
		if !ok || counter != center+offset {
			t.Fatalf("offset %d: counter=%d ok=%v", offset, counter, ok)
		}
	}
	if _, ok := verifyTOTP(secret, hotp(secret, center+2, 6), now); ok {
		t.Fatal("code outside the skew window accepted")
	}
	for _, bad := range []string{"", "12345", "abcdef", "1234567"} {
		if _, ok := verifyTOTP(secret, bad, now); ok {
			t.Fatalf("malformed code %q accepted", bad)
		}
	}
}

func TestMFAEncryption(t *testing.T) {
	key := bytes.Repeat([]byte{7}, 32)
	secret := []byte("super-secret-totp")
	enc, err := encryptMFA(key, secret)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(enc, secret) {
		t.Fatal("plaintext leaked into ciphertext")
	}
	got, err := decryptMFA(key, enc)
	if err != nil || !bytes.Equal(got, secret) {
		t.Fatalf("roundtrip: %q err=%v", got, err)
	}
	if _, err := decryptMFA(bytes.Repeat([]byte{8}, 32), enc); err == nil {
		t.Fatal("wrong key decrypted")
	}
	enc[len(enc)-1] ^= 0xff
	if _, err := decryptMFA(key, enc); err == nil {
		t.Fatal("tampered ciphertext decrypted")
	}
}

func TestRecoveryCodes(t *testing.T) {
	plain, hashes, err := generateRecoveryCodes()
	if err != nil {
		t.Fatal(err)
	}
	if len(plain) != mfaRecoveryCodes || len(hashes) != mfaRecoveryCodes {
		t.Fatalf("counts: %d/%d", len(plain), len(hashes))
	}
	seen := map[string]bool{}
	for i, code := range plain {
		if seen[code] {
			t.Fatalf("duplicate code %q", code)
		}
		seen[code] = true
		if len(normalizeRecoveryCode(code)) != 16 {
			t.Fatalf("normalized length: %q", code)
		}
		if bytes.Contains(hashes[i], []byte(normalizeRecoveryCode(code))) {
			t.Fatal("recovery code stored in plaintext")
		}
	}
}

func TestMFAKeyRotationPrimitives(t *testing.T) {
	key1 := bytes.Repeat([]byte{1}, 32)
	key2 := bytes.Repeat([]byte{2}, 32)
	enc, err := encryptMFA(key1, []byte("secret"))
	if err != nil {
		t.Fatal(err)
	}
	plain, index, err := decryptMFAWithKeys([][]byte{key2, key1}, enc)
	if err != nil || index != 1 || string(plain) != "secret" {
		t.Fatalf("plain=%q index=%d err=%v", plain, index, err)
	}
	if _, _, err := decryptMFAWithKeys([][]byte{key2}, enc); err == nil {
		t.Fatal("wrong key decrypted")
	}
}

func TestTOTPSecretShape(t *testing.T) {
	raw, encoded, err := generateTOTPSecret()
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) != mfaSecretBytes {
		t.Fatalf("raw = %d bytes", len(raw))
	}
	decoded, err := b32.DecodeString(encoded)
	if err != nil || !bytes.Equal(decoded, raw) {
		t.Fatalf("base32 roundtrip: %v", err)
	}
}
