package apperr

import "errors"

var (
	// ErrRecordNotFound is what repositories return when no row matches a lookup.
	ErrRecordNotFound = errors.New("record not found")
	// ErrInvalidInput is what usecases return when caller-supplied arguments
	// violate a domain invariant.
	ErrInvalidInput = errors.New("invalid input")
	// ErrConflict is what usecases and repositories return when the request
	// clashes with the current state, such as a run already active for a season.
	ErrConflict = errors.New("conflict")
	// ErrRateLimited is what a photo source returns when it answers 429; the
	// download is worth one retry after a pause.
	ErrRateLimited = errors.New("rate limited")
	// ErrUnavailable is what usecases return when an outside source they read
	// on demand, such as FIFA's API, does not answer.
	ErrUnavailable = errors.New("source unavailable")
)
