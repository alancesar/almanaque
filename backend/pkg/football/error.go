package football

import "errors"

var (
	// ErrRecordNotFound is what repositories return when no row matches a lookup.
	ErrRecordNotFound = errors.New("record not found")
	// ErrInvalidInput is what usecases return when caller-supplied arguments
	// violate a domain invariant.
	ErrInvalidInput = errors.New("invalid input")
)
