package handler

import (
	"context"
	"fmt"
	"net/http"

	"fifa-dataset/pkg/football"
)

type (
	// SeasonVisibility tells whether the public API shows a season.
	SeasonVisibility interface {
		Visible(ctx context.Context, seasonID uint) (bool, error)
	}
)

// RequireVisibleSeason is a middleware that answers 404 for a season the
// public API does not show, as if it did not exist. It reads the seasonID URL
// parameter, so it must run after the router has matched it.
func (rs Responder) RequireVisibleSeason(visibility SeasonVisibility) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			seasonID, err := URLUint(r, "seasonID")
			if err != nil {
				rs.Error(w, r, err)
				return
			}

			if err := rs.CheckVisible(r.Context(), visibility, seasonID); err != nil {
				rs.Error(w, r, err)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// CheckVisible returns an error wrapping football.ErrRecordNotFound when the
// public API does not show the season.
func (rs Responder) CheckVisible(ctx context.Context, visibility SeasonVisibility, seasonID uint) error {
	visible, err := visibility.Visible(ctx, seasonID)
	if err != nil {
		return err
	}

	if !visible {
		return fmt.Errorf("%w: season_id %d", football.ErrRecordNotFound, seasonID)
	}

	return nil
}
