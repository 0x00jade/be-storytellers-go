// Package apperr defines typed application errors that carry an HTTP status
// and a stable error code for the global error response middleware.
package apperr

import "net/http"

// Error is the canonical application error.
// It implements the error interface and carries an HTTP status + code.
type Error struct {
	Status  int
	Code    string
	Message string
}

func (e *Error) Error() string { return e.Message }

// New constructs a new Error.
func New(status int, code, message string) *Error {
	return &Error{Status: status, Code: code, Message: message}
}

// NotFound returns a 404 NOT_FOUND error.
func NotFound(message string) *Error { return New(http.StatusNotFound, "NOT_FOUND", message) }

// Forbidden returns a 403 FORBIDDEN error.
func Forbidden(message string) *Error { return New(http.StatusForbidden, "FORBIDDEN", message) }

// Unauthorized returns a 401 UNAUTHORIZED error.
func Unauthorized(message string) *Error {
	return New(http.StatusUnauthorized, "UNAUTHORIZED", message)
}

// Conflict returns a 409 CONFLICT error.
func Conflict(message string) *Error { return New(http.StatusConflict, "CONFLICT", message) }

// BadRequest returns a 400 BAD_REQUEST error.
func BadRequest(message string) *Error {
	return New(http.StatusBadRequest, "BAD_REQUEST", message)
}

// RateLimit returns a 429 RATE_LIMIT_EXCEEDED error.
func RateLimit(message string) *Error {
	return New(http.StatusTooManyRequests, "RATE_LIMIT_EXCEEDED", message)
}

// Internal returns a generic 500 INTERNAL_ERROR error.
func Internal(message string) *Error {
	return New(http.StatusInternalServerError, "INTERNAL_ERROR", message)
}

// As attempts to convert an arbitrary error to *Error, returning nil if not possible.
func As(err error) *Error {
	if err == nil {
		return nil
	}
	if e, ok := err.(*Error); ok {
		return e
	}
	return nil
}
