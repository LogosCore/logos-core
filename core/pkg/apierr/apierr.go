// Package apierr is the API's error contract: every error a client gets
// carries one machine-readable code (GraphQL extensions.code, the REST
// body's code), the same set on both, so a script branches on the code and
// shows the message.
//
// A resolver or handler returns an *Error (BadInput, NotFound, Forbidden,
// Conflict, ...) where it knows what went wrong. Errors made elsewhere are
// classified by Classify, which the GraphQL error presenter and the REST
// error writer both use: a missing document is NOT_FOUND, a refusal of
// operation access FORBIDDEN, a failure below the API (database, store,
// broker, a deadline) INTERNAL with a generic message, and a message a
// resolver wrote itself BAD_USER_INPUT.
package apierr

import (
	"errors"
	"fmt"
)

// The codes.
const (
	CodeBadInput        = "BAD_USER_INPUT"
	CodeNotFound        = "NOT_FOUND"
	CodeForbidden       = "FORBIDDEN"
	CodeConflict        = "CONFLICT"
	CodeUnauthenticated = "UNAUTHENTICATED"
	CodeRateLimited     = "RATE_LIMITED"
	CodeTooLarge        = "TOO_LARGE"
	CodeInternal        = "INTERNAL"
)

// Error is an error with its code. Its message is for people; Err, when
// set, is the cause, logged and never shown.
type Error struct {
	Code    string
	Message string
	Err     error
	// Extensions are more fields for GraphQL's extensions (beside code).
	Extensions map[string]any
}

func (e *Error) Error() string { return e.Message }

func (e *Error) Unwrap() error { return e.Err }

// New makes an error of code.
func New(code, msg string) *Error { return &Error{Code: code, Message: msg} }

// BadInput: the request is not valid.
func BadInput(format string, args ...any) *Error {
	return New(CodeBadInput, fmt.Sprintf(format, args...))
}

// NotFound: what the request names does not exist (or the caller may not
// know it does).
func NotFound(format string, args ...any) *Error {
	return New(CodeNotFound, fmt.Sprintf(format, args...))
}

// Conflict: the request does not fit the state it met (a stale revision,
// a name taken).
func Conflict(format string, args ...any) *Error {
	return New(CodeConflict, fmt.Sprintf(format, args...))
}

// ErrForbidden is what a refusal wraps: fmt.Errorf("%w: ...", ErrForbidden)
// reads "forbidden: ..." and classifies as FORBIDDEN.
var ErrForbidden = errors.New("forbidden")

// Forbidden: the caller may not do it.
func Forbidden(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrForbidden, fmt.Sprintf(format, args...))
}

// Internal wraps a failure below the API: the client sees msg alone.
func Internal(msg string, err error) *Error {
	return &Error{Code: CodeInternal, Message: msg, Err: err}
}
