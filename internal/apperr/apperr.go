// Package apperr defines the application error envelope. Internal causes are
// kept for logs and are never serialized to clients.
package apperr

import (
	"errors"
	"fmt"
	"net/http"
)

// Code is a stable, machine-readable error code.
type Code string

const (
	CodeInternal     Code = "internal"
	CodeInvalidInput Code = "invalid_input"
	CodeNotFound     Code = "not_found"
	CodeUnauthorized Code = "unauthorized"
	CodeForbidden    Code = "forbidden"
	CodeConflict     Code = "conflict"
	CodeUnavailable  Code = "unavailable"
	CodeRateLimited  Code = "rate_limited"

	CodeBookingConflict    Code = "booking_conflict"
	CodeCancellationWindow Code = "cancellation_window_passed"
	CodeRescheduleLimit    Code = "reschedule_limit_reached"
	CodeIdempotencyReuse   Code = "idempotency_key_reuse"
	CodeInvalidTransition  Code = "invalid_transition"
)

// Error is a safe client-facing error with an optional internal cause.
type Error struct {
	Code    Code
	Status  int
	Message string
	cause   error
}

func (e *Error) Error() string {
	if e.cause != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.cause)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Unwrap exposes the internal cause to errors.Is/As (for logs only).
func (e *Error) Unwrap() error { return e.cause }

// New builds an error without an internal cause.
func New(code Code, status int, message string) *Error {
	return &Error{Code: code, Status: status, Message: message}
}

// Wrap builds an error with an internal cause.
func Wrap(code Code, status int, message string, cause error) *Error {
	return &Error{Code: code, Status: status, Message: message, cause: cause}
}

// From converts any error to a safe *Error. Unknown errors become 500 and keep
// their cause for server-side logging.
func From(err error) *Error {
	var e *Error
	if errors.As(err, &e) {
		return e
	}
	return Wrap(CodeInternal, http.StatusInternalServerError, "internal error", err)
}

// Common constructors.
func Invalid(message string) *Error {
	return New(CodeInvalidInput, http.StatusBadRequest, message)
}
func NotFound(message string) *Error {
	return New(CodeNotFound, http.StatusNotFound, message)
}
func Unauthorized(message string) *Error {
	return New(CodeUnauthorized, http.StatusUnauthorized, message)
}
func Forbidden(message string) *Error {
	return New(CodeForbidden, http.StatusForbidden, message)
}
func Conflict(message string) *Error {
	return New(CodeConflict, http.StatusConflict, message)
}
func Unavailable(message string) *Error {
	return New(CodeUnavailable, http.StatusServiceUnavailable, message)
}
func RateLimited(message string) *Error {
	return New(CodeRateLimited, http.StatusTooManyRequests, message)
}
