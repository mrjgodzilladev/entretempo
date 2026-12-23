package config

import (
	"bytes"
	"encoding/base64"
	"log/slog"
	"testing"
)

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestLoadValid(t *testing.T) {
	cfg, err := Load(env(map[string]string{
		"DATABASE_URL":       "postgres://user:pass@localhost:5432/db",
		"APP_DEFAULT_LOCALE": "pt-BR",
		"LOG_LEVEL":          "debug",
	}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Addr != ":8080" || cfg.Env != "development" || cfg.LogLevel != slog.LevelDebug || cfg.DefaultLocale != "pt-BR" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}

func TestLoadRequiresDatabaseURL(t *testing.T) {
	if _, err := Load(env(nil)); err == nil {
		t.Fatal("expected error for missing DATABASE_URL")
	}
}

func TestLoadRejectsNonPostgresURL(t *testing.T) {
	for _, dsn := range []string{"sqlite:///tmp/x.db", "mysql://localhost/x", "postgres://"} {
		if _, err := Load(env(map[string]string{"DATABASE_URL": dsn})); err == nil {
			t.Fatalf("expected error for %q", dsn)
		}
	}
}

func TestLoadRejectsUnknownLocale(t *testing.T) {
	if _, err := Load(env(map[string]string{
		"DATABASE_URL":       "postgres://localhost/db",
		"APP_DEFAULT_LOCALE": "xx-YY",
	})); err == nil {
		t.Fatal("expected error for unsupported locale")
	}
}

func TestLoadRejectsInvalidLogLevel(t *testing.T) {
	if _, err := Load(env(map[string]string{
		"DATABASE_URL": "postgres://localhost/db",
		"LOG_LEVEL":    "loud",
	})); err == nil {
		t.Fatal("expected error for invalid log level")
	}
}

func TestMFAEncryptionKey(t *testing.T) {
	first := bytes.Repeat([]byte{1}, 32)
	second := bytes.Repeat([]byte{2}, 32)
	valid := base64.StdEncoding.EncodeToString(first)
	cfg, err := Load(env(map[string]string{
		"DATABASE_URL":       "postgres://localhost/db",
		"MFA_ENCRYPTION_KEY": valid,
	}))
	if err != nil || len(cfg.MFAEncryptionKey) != 32 {
		t.Fatalf("valid key: len=%d err=%v", len(cfg.MFAEncryptionKey), err)
	}
	cfg, err = Load(env(map[string]string{
		"DATABASE_URL":        "postgres://localhost/db",
		"MFA_ENCRYPTION_KEYS": valid + "," + base64.StdEncoding.EncodeToString(second),
	}))
	if err != nil || len(cfg.MFAEncryptionKeys) != 2 || !bytes.Equal(cfg.MFAEncryptionKey, first) {
		t.Fatalf("rotation keys: %d err=%v", len(cfg.MFAEncryptionKeys), err)
	}
	for _, bad := range []string{
		"not-base64",
		base64.StdEncoding.EncodeToString([]byte("short")),
		valid + ",not-base64",
	} {
		if _, err := Load(env(map[string]string{
			"DATABASE_URL":        "postgres://localhost/db",
			"MFA_ENCRYPTION_KEYS": bad,
		})); err == nil {
			t.Fatalf("expected error for %q", bad)
		}
	}
}

func TestTrustedProxies(t *testing.T) {
	cfg, err := Load(env(map[string]string{
		"DATABASE_URL":    "postgres://localhost/db",
		"TRUSTED_PROXIES": "10.0.0.0/8, 192.168.1.10, 2001:db8::/32",
	}))
	if err != nil {
		t.Fatalf("valid list: %v", err)
	}
	if len(cfg.TrustedProxies) != 3 {
		t.Fatalf("proxies = %v", cfg.TrustedProxies)
	}
	for _, bad := range []string{"not-an-ip", "10.0.0.0/99", "2001:db8::/129"} {
		if _, err := Load(env(map[string]string{
			"DATABASE_URL":    "postgres://localhost/db",
			"TRUSTED_PROXIES": bad,
		})); err == nil {
			t.Fatalf("expected error for %q", bad)
		}
	}
}
