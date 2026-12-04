package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// ErrorKind says what went wrong with a call to a provider, the same for
// every provider.
type ErrorKind string

const (
	ErrRateLimit  ErrorKind = "rate_limit" // too many requests; see RetryAfter
	ErrOverloaded ErrorKind = "overloaded" // the provider is over capacity
	ErrAuth       ErrorKind = "auth"       // the key was refused
	ErrNotFound   ErrorKind = "not_found"  // no such model, or no API at that address
	ErrBadRequest ErrorKind = "bad_request"
	ErrServer     ErrorKind = "server"    // the provider failed
	ErrNetwork    ErrorKind = "network"   // the provider couldn't be reached
	ErrMalformed  ErrorKind = "malformed" // the answer made no sense
)

// Error is a failed call to a provider.
type Error struct {
	Provider ProviderKind
	Kind     ErrorKind
	// Status is the HTTP status; 0 when there was no answer.
	Status int
	// RetryAfter is how long the provider asked callers to wait; 0 when
	// it didn't say.
	RetryAfter time.Duration
	// Message is the provider's own account of it, shortened.
	Message string
	// Err is the cause, when there is one.
	Err error
}

func (e *Error) Error() string {
	name := providerLabel(e.Provider)
	switch {
	case e.Kind == ErrRateLimit || e.Kind == ErrOverloaded:
		// "rate limit" and "retry after" are what RetryDelayForText
		// reads back out of a stored error.
		if e.RetryAfter > 0 {
			return fmt.Sprintf("%s rate limit (HTTP %d, retry after %s): %s", name, e.Status, e.RetryAfter, e.Message)
		}
		return fmt.Sprintf("%s rate limit (HTTP %d): %s", name, e.Status, e.Message)
	case e.Status != 0:
		return fmt.Sprintf("%s API error (%d): %s", name, e.Status, e.Message)
	case e.Err != nil && e.Message == "":
		return fmt.Sprintf("%s: %v", name, e.Err)
	case e.Err != nil:
		return fmt.Sprintf("%s: %s: %v", name, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s", name, e.Message)
}

func (e *Error) Unwrap() error { return e.Err }

// Retryable reports whether the same call may succeed later.
func (e *Error) Retryable() bool {
	switch e.Kind {
	case ErrRateLimit, ErrOverloaded, ErrServer, ErrNetwork:
		return !errors.Is(e.Err, context.Canceled) && !errors.Is(e.Err, context.DeadlineExceeded)
	}
	return false
}

// AsError is err as a provider failure, or nil.
func AsError(err error) *Error {
	var e *Error
	if errors.As(err, &e) {
		return e
	}
	return nil
}

// IsRateLimit reports whether err is a provider asking callers to slow
// down: too many requests, or over capacity.
func IsRateLimit(err error) bool {
	e := AsError(err)
	return e != nil && (e.Kind == ErrRateLimit || e.Kind == ErrOverloaded)
}

// statusError is the failure an HTTP status other than 200 stands for.
func statusError(kind ProviderKind, resp *http.Response, body []byte) *Error {
	e := &Error{Provider: kind, Status: resp.StatusCode, Message: errorMessage(body)}
	switch status := resp.StatusCode; {
	case status == http.StatusTooManyRequests:
		e.Kind = ErrRateLimit
	case status == 529 || status == http.StatusServiceUnavailable:
		e.Kind = ErrOverloaded
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		e.Kind = ErrAuth
	case status == http.StatusNotFound:
		e.Kind = ErrNotFound
	case status >= 500:
		e.Kind = ErrServer
	default:
		e.Kind = ErrBadRequest
	}
	if e.Kind == ErrRateLimit || e.Kind == ErrOverloaded {
		e.RetryAfter = parseRetryAfter(resp.Header.Get("Retry-After"), time.Now())
	}
	return e
}

func malformed(kind ProviderKind, format string, args ...any) *Error {
	return &Error{Provider: kind, Kind: ErrMalformed, Message: fmt.Sprintf(format, args...)}
}

// errorMessage is what an error body says, shortened: the message inside
// the JSON every provider answers with, or the body itself.
func errorMessage(body []byte) string {
	var shaped struct {
		Error json.RawMessage `json:"error"`
	}
	if json.Unmarshal(body, &shaped) == nil && len(shaped.Error) > 0 {
		var detail struct {
			Message string `json:"message"`
		}
		var text string
		switch {
		case json.Unmarshal(shaped.Error, &text) == nil && text != "": // Ollama: {"error": "…"}
			return truncate(text, maxErrorText)
		case json.Unmarshal(shaped.Error, &detail) == nil && detail.Message != "":
			return truncate(detail.Message, maxErrorText)
		}
	}
	return truncate(strings.TrimSpace(string(body)), maxErrorText)
}

const maxErrorText = 300

// truncate shortens text to at most max bytes, on a rune boundary.
func truncate(text string, max int) string {
	if len(text) <= max {
		return text
	}
	cut := max
	for cut > 0 && !isRuneStart(text[cut]) {
		cut--
	}
	return text[:cut] + "..."
}

func isRuneStart(b byte) bool { return b&0xC0 != 0x80 }

// parseRetryAfter reads a Retry-After header: a number of seconds, or a
// date. 0 when it is absent, past or unreadable.
func parseRetryAfter(value string, now time.Time) time.Duration {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0
	}
	if secs, err := strconv.Atoi(value); err == nil {
		return max(time.Duration(secs)*time.Second, 0)
	}
	if at, err := http.ParseTime(value); err == nil {
		return max(at.Sub(now), 0)
	}
	return 0
}

// UserError is a failed call to a provider as a failure meant for the
// user: what went wrong in a sentence, with the provider's own words
// after it. An error that already is one, and nil, pass through.
func UserError(err error) error {
	var shown *core.Error
	if err == nil || errors.As(err, &shown) {
		return err
	}
	failure := AsError(err)
	if failure == nil {
		return core.Errorf(core.ErrInvalid, "%v", err)
	}
	name := providerLabel(failure.Provider)
	detail := failure.Message
	if detail == "" && failure.Err != nil {
		detail = failure.Err.Error()
	}
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return core.Errorf(core.ErrUnavailable, "%s didn't answer in time", name)
	case errors.Is(err, context.Canceled):
		return core.Errorf(core.ErrUnavailable, "the call to %s was stopped", name)
	}
	switch failure.Kind {
	case ErrAuth:
		return core.Errorf(core.ErrInvalid, "%s refused the API key: %s", name, detail)
	case ErrNotFound:
		return core.Errorf(core.ErrInvalid, "%s doesn't have that model, or there is no API at that address: %s", name, detail)
	case ErrRateLimit:
		return core.Errorf(core.ErrUnavailable, "%s is limiting requests; try again later: %s", name, detail)
	case ErrOverloaded, ErrServer:
		return core.Errorf(core.ErrUnavailable, "%s is having trouble; try again later: %s", name, detail)
	case ErrNetwork:
		if failure.Err != nil {
			detail = failure.Err.Error()
		}
		return core.Errorf(core.ErrUnavailable, "%s couldn't be reached: %s", name, detail)
	case ErrMalformed:
		return core.Errorf(core.ErrUnavailable, "%s answered with something BRUV can't read: %s", name, detail)
	}
	return core.Errorf(core.ErrInvalid, "%s refused the request: %s", name, detail)
}
