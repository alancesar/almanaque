package apperr

import (
	"errors"
	"time"
)

var (
	// ErrRecordNotFound is what repositories return when no row matches a lookup.
	ErrRecordNotFound = errors.New("record not found")
	// ErrInvalidInput is what usecases return when caller-supplied arguments
	// violate a domain invariant.
	ErrInvalidInput = errors.New("invalid input")
	// ErrConflict is what usecases and repositories return when the request
	// clashes with the current state, such as a run already active for a season.
	ErrConflict = errors.New("conflict")
	// ErrRateLimited is what a photo source returns when it answers 429, as a
	// RateLimitError; the download is worth a retry after a pause.
	ErrRateLimited = errors.New("rate limited")
	// ErrUnavailable is what usecases return when an outside source they read
	// on demand, such as FIFA's API, does not answer.
	ErrUnavailable = errors.New("source unavailable")
)

type (
	// RateLimitError is an ErrRateLimited that carries how long the source asked
	// to wait.
	RateLimitError struct {
		// RetryAfter is zero when the source did not say.
		RetryAfter time.Duration
	}
)

func (e RateLimitError) Error() string {
	if e.RetryAfter <= 0 {
		return ErrRateLimited.Error()
	}

	return ErrRateLimited.Error() + ", retry after " + e.RetryAfter.String()
}

// Unwrap makes a RateLimitError match ErrRateLimited.
func (RateLimitError) Unwrap() error {
	return ErrRateLimited
}
