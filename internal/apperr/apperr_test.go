package apperr

import (
	"errors"
	"net/http"
	"testing"
)

func TestFromKnown(t *testing.T) {
	e := From(NotFound("booking not found"))
	if e.Status != http.StatusNotFound || e.Code != CodeNotFound {
		t.Fatalf("unexpected: %+v", e)
	}
}

func TestFromUnknownHidesCause(t *testing.T) {
	e := From(errors.New("pq: relation secret_table does not exist"))
	if e.Status != http.StatusInternalServerError || e.Code != CodeInternal {
		t.Fatalf("unexpected: %+v", e)
	}
	if e.Message != "internal error" {
		t.Fatalf("internal cause leaked into message: %q", e.Message)
	}
	if !errors.Is(e, e.cause) {
		t.Fatal("cause should be preserved for logs")
	}
}

func TestWrapPreservesCause(t *testing.T) {
	cause := errors.New("connection refused")
	e := Wrap(CodeUnavailable, http.StatusServiceUnavailable, "database unavailable", cause)
	if !errors.Is(e, cause) {
		t.Fatal("cause not preserved")
	}
	if e.Error() == "" {
		t.Fatal("empty error string")
	}
}
