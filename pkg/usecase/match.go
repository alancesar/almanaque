package usecase

import (
	"context"
	"errors"

	"fifa-dataset/pkg/football"
)

type (
	MatchClient interface {
		GetMatchesBySeasonID(seasonID uint) ([]football.Match, error)
	}

	MatchRepository interface {
		SaveMatch(ctx context.Context, match football.Match) error
		GetMatchByID(ctx context.Context, matchID uint) (football.Match, error)
	}

	MatchEventPublisher interface {
		PublishMatchSaved(ctx context.Context, match football.Match) error
	}

	FetchMatches struct {
		c MatchClient
		r MatchRepository
		p MatchEventPublisher
	}
)

func NewFetchMatches(c MatchClient, r MatchRepository, p MatchEventPublisher) *FetchMatches {
	return &FetchMatches{
		c: c,
		r: r,
		p: p,
	}
}

func (uc FetchMatches) Execute(ctx context.Context, season football.Season) error {
	matches, err := uc.c.GetMatchesBySeasonID(season.SeasonID)
	if err != nil {
		return err
	}

	for _, m := range matches {
		if _, err := uc.r.GetMatchByID(ctx, m.MatchID); errors.Is(err, football.ErrRecordNotFound) {
			if err := uc.r.SaveMatch(ctx, m); err != nil {
				return err
			}
		} else if err != nil {
			return err
		}

		// Published even when the match already existed, so a pipeline re-run
		// re-drives the details consumer (which is idempotent).
		if err := uc.p.PublishMatchSaved(ctx, m); err != nil {
			return err
		}
	}

	return nil
}
