package logging

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func TestRedaction(t *testing.T) {
	var buf bytes.Buffer
	log := New(&buf, slog.LevelInfo)
	log.Info("login",
		"password", "hunter2",
		"authorization", "Bearer abc",
		"customer_email", "ana@example.test",
		"safe_field", "visible",
	)
	out := buf.String()
	for _, forbidden := range []string{"hunter2", "Bearer abc", "ana@example.test"} {
		if strings.Contains(out, forbidden) {
			t.Fatalf("sensitive value %q leaked: %s", forbidden, out)
		}
	}
	for _, expected := range []string{"[REDACTED]", "a***@example.test", "visible"} {
		if !strings.Contains(out, expected) {
			t.Fatalf("expected %q in output: %s", expected, out)
		}
	}
}

func TestSanitizePath(t *testing.T) {
	cases := map[string]string{
		"/api/v1/public/lab/manage/secret-token":         "/api/v1/public/lab/manage/[REDACTED]",
		"/api/v1/public/lab/manage/secret-token/cancel":  "/api/v1/public/lab/manage/[REDACTED]/cancel",
		"/api/v1/public/lab/manage/secret-token/resched": "/api/v1/public/lab/manage/[REDACTED]/resched",
		"/api/v1/public/lab/bookings":                    "/api/v1/public/lab/bookings",
		"/healthz":                                       "/healthz",
	}
	for in, want := range cases {
		if got := SanitizePath(in); got != want {
			t.Errorf("SanitizePath(%q) = %q, want %q", in, got, want)
		}
	}
}
