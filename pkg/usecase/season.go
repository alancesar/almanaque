package usecase

import (
	"context"
	"errors"

	"fifa-dataset/pkg/football"
)

type (
	// SeasonClient fetches seasons from the FIFA API.
	SeasonClient interface {
		GetSeason(seasonID uint) (football.Season, error)
	}

	// SeasonRepository saves and looks up seasons.
	SeasonRepository interface {
		SaveSeason(ctx context.Context, season football.Season) error
		GetSeasonByID(ctx context.Context, seasonID uint) (football.Season, error)
	}

	// SeasonEventPublisher announces that a season has been saved.
	SeasonEventPublisher interface {
		PublishSeasonSaved(ctx context.Context, season football.Season) error
	}

	// FetchSeason saves a season and announces it.
	FetchSeason struct {
		c SeasonClient
		r SeasonRepository
		p SeasonEventPublisher
	}
)

// NewFetchSeason wires a FetchSeason from its client, repository and publisher.
func NewFetchSeason(c SeasonClient, r SeasonRepository, p SeasonEventPublisher) *FetchSeason {
	return &FetchSeason{
		c: c,
		r: r,
		p: p,
	}
}

// Execute fetches the season, saves it if it is not stored yet and publishes the
// season-saved event.
func (uc FetchSeason) Execute(ctx context.Context, seasonID uint) error {
	season, err := uc.c.GetSeason(seasonID)
	if err != nil {
		return err
	}

	if _, err := uc.r.GetSeasonByID(ctx, seasonID); errors.Is(err, football.ErrRecordNotFound) {
		if err := uc.r.SaveSeason(ctx, season); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}

	// Published even when the season already existed, so a backfill re-run
	// re-drives the whole downstream chain (every consumer is idempotent).
	return uc.p.PublishSeasonSaved(ctx, season)
}
