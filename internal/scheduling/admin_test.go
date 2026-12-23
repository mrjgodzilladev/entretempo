package scheduling

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestValidClockWindow(t *testing.T) {
	cases := []struct {
		start, end string
		want       bool
	}{
		{"08:00", "18:00", true},
		{"08:00", "08:00", false},
		{"18:00", "08:00", false},
		{"09:00", "10:00", true},
		{"9:00", "10:00", true}, // time.Parse accepts a single-digit hour
		{"08:00", "25:00", false},
		{"", "18:00", false},
		{"08:00", "nope", false},
	}
	for _, c := range cases {
		if got := validClockWindow(c.start, c.end); got != c.want {
			t.Errorf("validClockWindow(%q, %q) = %v, want %v", c.start, c.end, got, c.want)
		}
	}
}

func TestMapPGError(t *testing.T) {
	cases := []struct {
		code string
		want error
	}{
		{"23P01", ErrConflict},
		{"42501", ErrForbidden},
		{"40001", ErrRetry},
		{"55P03", ErrLockTimeout},
		{"08006", ErrUnavailable},
		{"53300", ErrUnavailable},
	}
	for _, c := range cases {
		got := MapPGError(&pgconn.PgError{Code: c.code, Message: "synthetic"})
		if !errors.Is(got, c.want) {
			t.Errorf("MapPGError(%s) = %v, want %v", c.code, got, c.want)
		}
	}
	if got := MapPGError(errors.New("plain")); got == nil || errors.Is(got, ErrUnavailable) {
		t.Errorf("plain error must pass through, got %v", got)
	}
}
