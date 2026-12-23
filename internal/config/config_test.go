package config

import (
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
