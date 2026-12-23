// Package logging builds structured loggers with redaction of sensitive keys.
package logging

import (
	"io"
	"log/slog"
	"regexp"
	"strings"
)

var sensitiveKeys = []string{
	"password", "passwd", "secret", "token", "authorization",
	"cookie", "api_key", "apikey", "csrf", "dsn",
}

// New returns a JSON logger that redacts sensitive attributes.
func New(w io.Writer, level slog.Level) *slog.Logger {
	h := slog.NewJSONHandler(w, &slog.HandlerOptions{
		Level:       level,
		ReplaceAttr: redact,
	})
	return slog.New(h)
}

func redact(_ []string, a slog.Attr) slog.Attr {
	key := strings.ToLower(a.Key)
	for _, s := range sensitiveKeys {
		if strings.Contains(key, s) {
			return slog.String(a.Key, "[REDACTED]")
		}
	}
	if strings.Contains(key, "email") {
		return slog.String(a.Key, maskEmail(a.Value.String()))
	}
	return a
}

func maskEmail(v string) string {
	at := strings.IndexByte(v, '@')
	if at <= 0 {
		return "[REDACTED]"
	}
	return v[:1] + "***" + v[at:]
}

// manageTokenPath matches bearer manage tokens embedded in public URL paths,
// e.g. /api/v1/public/lab/manage/<token>/cancel.
var manageTokenPath = regexp.MustCompile(`(/manage/)[^/?#]+`)

// SanitizePath removes path-embedded bearer tokens before a path is logged.
func SanitizePath(p string) string {
	return manageTokenPath.ReplaceAllString(p, "${1}[REDACTED]")
}
