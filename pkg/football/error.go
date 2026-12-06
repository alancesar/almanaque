package football

import "errors"

var (
	// ErrRecordNotFound is what repositories return when no row matches a lookup.
	ErrRecordNotFound = errors.New("record not found")
)
