// Package config loads and validates the application configuration from the
// environment. It never logs or returns secret values.
package config

import (
	"encoding/base64"
	"fmt"
	"log/slog"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

// SupportedLocales is the set of locales the foundation knows about.
var SupportedLocales = []string{"pt-BR", "en"}

// Config is the validated runtime configuration.
type Config struct {
	Addr                  string
	DatabaseURL           string
	MigrationDatabaseURL  string
	Env                   string
	LogLevel              slog.Level
	DefaultLocale         string
	Version               string
	CookieSecure          bool
	SessionTTL            time.Duration
	SessionIdleTTL        time.Duration
	DBMaxConns            int32
	LoginRateLimit        int
	PublicRateLimit       int
	AvailabilityRateLimit int
	RateLimitBackend      string
	TrustedProxies        []netip.Prefix
	MFAEncryptionKey      []byte
	MetricsToken          string
}

// Load reads configuration through getenv (normally os.Getenv) and validates it.
func Load(getenv func(string) string) (Config, error) {
	cfg := Config{
		Addr:          envOr(getenv, "APP_ADDR", ":8080"),
		DatabaseURL:   strings.TrimSpace(getenv("DATABASE_URL")),
		Env:           envOr(getenv, "APP_ENV", "development"),
		DefaultLocale: envOr(getenv, "APP_DEFAULT_LOCALE", "pt-BR"),
		Version:       envOr(getenv, "APP_VERSION", "dev"),
		CookieSecure:  strings.ToLower(envOr(getenv, "APP_COOKIE_SECURE", "true")) != "false",
	}
	cfg.MigrationDatabaseURL = strings.TrimSpace(getenv("MIGRATION_DATABASE_URL"))
	if cfg.MigrationDatabaseURL == "" {
		cfg.MigrationDatabaseURL = cfg.DatabaseURL
	}
	var err error
	if cfg.SessionTTL, err = time.ParseDuration(envOr(getenv, "SESSION_TTL", "12h")); err != nil || cfg.SessionTTL <= 0 {
		return Config{}, fmt.Errorf("SESSION_TTL must be a positive duration")
	}
	if cfg.SessionIdleTTL, err = time.ParseDuration(envOr(getenv, "SESSION_IDLE_TTL", "30m")); err != nil || cfg.SessionIdleTTL <= 0 {
		return Config{}, fmt.Errorf("SESSION_IDLE_TTL must be a positive duration")
	}
	maxConns, err := strconv.Atoi(envOr(getenv, "DB_MAX_CONNS", "10"))
	if err != nil || maxConns < 1 {
		return Config{}, fmt.Errorf("DB_MAX_CONNS must be a positive integer")
	}
	cfg.DBMaxConns = int32(maxConns)
	for name, target := range map[string]*int{
		"RATE_LIMIT_LOGIN":        &cfg.LoginRateLimit,
		"RATE_LIMIT_PUBLIC":       &cfg.PublicRateLimit,
		"RATE_LIMIT_AVAILABILITY": &cfg.AvailabilityRateLimit,
	} {
		def := "10"
		if name == "RATE_LIMIT_LOGIN" {
			def = "5"
		} else if name == "RATE_LIMIT_AVAILABILITY" {
			def = "60"
		}
		v, err := strconv.Atoi(envOr(getenv, name, def))
		if err != nil || v < 1 {
			return Config{}, fmt.Errorf("%s must be a positive integer", name)
		}
		*target = v
	}

	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}
	u, err := url.Parse(cfg.DatabaseURL)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || u.Host == "" {
		return Config{}, fmt.Errorf("DATABASE_URL must be a postgres:// or postgresql:// URL with a host")
	}
	if cfg.MigrationDatabaseURL != "" {
		mu, err := url.Parse(cfg.MigrationDatabaseURL)
		if err != nil || (mu.Scheme != "postgres" && mu.Scheme != "postgresql") || mu.Host == "" {
			return Config{}, fmt.Errorf("MIGRATION_DATABASE_URL must be a postgres:// or postgresql:// URL with a host")
		}
	}
	if !slices.Contains(SupportedLocales, cfg.DefaultLocale) {
		return Config{}, fmt.Errorf("APP_DEFAULT_LOCALE %q is not supported (allowed: %s)", cfg.DefaultLocale, strings.Join(SupportedLocales, ", "))
	}
	level, err := parseLevel(envOr(getenv, "LOG_LEVEL", "info"))
	if err != nil {
		return Config{}, err
	}
	cfg.LogLevel = level
	cfg.RateLimitBackend = strings.ToLower(envOr(getenv, "RATE_LIMIT_BACKEND", "memory"))
	if cfg.RateLimitBackend != "memory" && cfg.RateLimitBackend != "postgres" {
		return Config{}, fmt.Errorf("RATE_LIMIT_BACKEND must be memory or postgres")
	}
	cfg.TrustedProxies, err = ParseTrustedProxies(getenv("TRUSTED_PROXIES"))
	if err != nil {
		return Config{}, err
	}
	if raw := strings.TrimSpace(getenv("MFA_ENCRYPTION_KEY")); raw != "" {
		key, err := base64.StdEncoding.DecodeString(raw)
		if err != nil || len(key) != 32 {
			return Config{}, fmt.Errorf("MFA_ENCRYPTION_KEY must be base64 of exactly 32 bytes")
		}
		cfg.MFAEncryptionKey = key
	}
	cfg.MetricsToken = strings.TrimSpace(getenv("METRICS_TOKEN"))
	return cfg, nil
}

// ParseTrustedProxies reads a comma-separated list of IPs/CIDRs. Forwarded
// headers are honored only when the immediate peer belongs to this list.
func ParseTrustedProxies(raw string) ([]netip.Prefix, error) {
	var out []netip.Prefix
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if strings.Contains(part, "/") {
			p, err := netip.ParsePrefix(part)
			if err != nil {
				return nil, fmt.Errorf("TRUSTED_PROXIES: invalid CIDR %q", part)
			}
			out = append(out, p.Masked())
			continue
		}
		a, err := netip.ParseAddr(part)
		if err != nil {
			return nil, fmt.Errorf("TRUSTED_PROXIES: invalid IP %q", part)
		}
		out = append(out, netip.PrefixFrom(a, a.BitLen()))
	}
	return out, nil
}

func envOr(getenv func(string) string, key, fallback string) string {
	if v := strings.TrimSpace(getenv(key)); v != "" {
		return v
	}
	return fallback
}

func parseLevel(raw string) (slog.Level, error) {
	switch strings.ToLower(raw) {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn", "warning":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return 0, fmt.Errorf("LOG_LEVEL %q is invalid (allowed: debug, info, warn, error)", raw)
	}
}
