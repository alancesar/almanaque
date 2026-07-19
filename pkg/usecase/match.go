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

func (uc FetchMatches) Execute(ctx context.Context, seasonID uint) error {
	matches, err := uc.c.GetMatchesBySeasonID(seasonID)
	if err != nil {
		return err
	}

	for _, m := range matches {
		if _, err := uc.r.GetMatchByID(ctx, m.MatchID); err == nil {
			continue
		} else if !errors.Is(err, football.ErrRecordNotFound) {
			return err
		}

		if err := uc.r.SaveMatch(ctx, m); err != nil {
			return err
		}

		if err := uc.p.PublishMatchSaved(ctx, m); err != nil {
			return err
		}
	}

	return nil
}
