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

	FetchSeason struct {
		c SeasonClient
		r SeasonRepository
	}
)

func NewFetchSeason(c SeasonClient, r SeasonRepository) *FetchSeason {
	return &FetchSeason{
		c: c,
		r: r,
	}
}

func (uc FetchSeason) Execute(ctx context.Context, seasonID uint) error {
	season, err := uc.c.GetSeason(seasonID)
	if err != nil {
		return err
	}

	if _, err := uc.r.GetSeasonByID(ctx, seasonID); err == nil {
		return nil
	} else if !errors.Is(err, football.ErrRecordNotFound) {
		return err
	}

	if err := uc.r.SaveSeason(ctx, season); err != nil {
		return err
	}

	return nil
}
