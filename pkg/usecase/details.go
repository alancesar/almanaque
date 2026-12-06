package usecase

import (
	"context"
	"errors"

	"fifa-dataset/pkg/football"
)

type (
	MatchDetailsClient interface {
		GetMatchDetails(matchID uint) (football.MatchDetails, error)
	}

	MatchDetailsRepository interface {
		SaveMatchDetails(ctx context.Context, details football.MatchDetails) error
		GetMatchDetails(ctx context.Context, matchID uint) (football.MatchDetails, error)
	}

	FetchMatchDetails struct {
		c MatchDetailsClient
		r MatchDetailsRepository
	}
)

func NewFetchMatchDetails(c MatchDetailsClient, r MatchDetailsRepository) *FetchMatchDetails {
	return &FetchMatchDetails{
		c: c,
		r: r,
	}
}

func (uc FetchMatchDetails) Execute(ctx context.Context, matchID uint) error {
	if _, err := uc.r.GetMatchDetails(ctx, matchID); err == nil {
		return nil
	} else if !errors.Is(err, football.ErrRecordNotFound) {
		return err
	}

	details, err := uc.c.GetMatchDetails(matchID)
	if err != nil {
		return err
	}

	return uc.r.SaveMatchDetails(ctx, details)
}
