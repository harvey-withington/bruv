// Package core holds BRUV's domain types. It imports nothing else from
// BRUV (seams_test.go), so every other package can depend on it.
package core

import (
	"errors"
	"fmt"
)

// ErrorCode says what kind of failure a call hit. It crosses the API, so
// the UI can react to the kind (re-pair on unauthorized, say) without
// reading the message.
type ErrorCode string

const (
	ErrNotFound     ErrorCode = "not_found"
	ErrInvalid      ErrorCode = "invalid"
	ErrConflict     ErrorCode = "conflict"
	ErrUnauthorized ErrorCode = "unauthorized"
	ErrUnavailable  ErrorCode = "unavailable"
	// ErrUnsupported: this BRUV has no such call (it is older than the caller).
	ErrUnsupported ErrorCode = "unsupported"
	ErrInternal    ErrorCode = "internal"
)

// Error is a failure meant for the user: Message is shown as it is.
type Error struct {
	Code    ErrorCode
	Message string
}

func (e *Error) Error() string { return e.Message }

// Errorf builds an Error of the given kind.
func Errorf(code ErrorCode, format string, args ...any) *Error {
	return &Error{Code: code, Message: fmt.Sprintf(format, args...)}
}

// CodeOf is err's kind: its Error's code, or internal for any other error.
func CodeOf(err error) ErrorCode {
	var e *Error
	if errors.As(err, &e) {
		return e.Code
	}
	return ErrInternal
}
