package usecase

import (
	"context"
	"errors"

	"fifa-dataset/pkg/football"
)

type (
	SeasonClient interface {
		GetSeason(seasonID uint) (football.Season, error)
	}

	SeasonRepository interface {
		SaveSeason(ctx context.Context, season football.Season) error
		GetSeasonByID(ctx context.Context, seasonID uint) (football.Season, error)
	}

	SeasonEventPublisher interface {
		PublishSeasonSaved(ctx context.Context, season football.Season) error
	}

	FetchSeason struct {
		c SeasonClient
		r SeasonRepository
		p SeasonEventPublisher
	}
)

func NewFetchSeason(c SeasonClient, r SeasonRepository, p SeasonEventPublisher) *FetchSeason {
	return &FetchSeason{
		c: c,
		r: r,
		p: p,
	}
}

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
