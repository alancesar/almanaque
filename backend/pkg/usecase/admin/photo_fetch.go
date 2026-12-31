package admin

import (
	"context"
	"errors"
	"time"

	"almanaque/pkg/apperr"
)

const (
	// photoRetryWait is how long to wait after a rate-limited answer that does not
	// say, and photoMaxRetryWait the longest a run waits for one that does:
	// Wikimedia asks for up to ten minutes.
	photoRetryWait    = 30 * time.Second
	photoMaxRetryWait = 15 * time.Minute

	// photoTries is how many times in a row the source can refuse a photo before
	// the run stops.
	photoTries = 5
)

// fetchPhoto runs download, waiting as long as the source asks when it rate-limits,
// or retryWait when it does not say. The error still wraps apperr.ErrRateLimited
// when it kept refusing.
func fetchPhoto(ctx context.Context, retryWait time.Duration, download func() error) error {
	for try := 1; ; try++ {
		err := download()
		if !errors.Is(err, apperr.ErrRateLimited) || try == photoTries {
			return err
		}

		wait := retryWait

		var limit apperr.RateLimitError
		if errors.As(err, &limit) && limit.RetryAfter > 0 {
			wait = min(limit.RetryAfter, photoMaxRetryWait)
		}

		if err := sleep(ctx, wait); err != nil {
			return err
		}
	}
}
