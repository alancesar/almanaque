package usecase

import (
	"context"
	"fifa-dataset/pkg/football"
)

type (
	MatchDetailsClient interface {
		GetMatchDetails(matchID uint) (football.MatchDetails, error)
	}

	MatchDetailsRepository interface {
		SaveMatchDetails(ctx context.Context, details football.MatchDetails) error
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
	details, err := uc.c.GetMatchDetails(matchID)
	if err != nil {
		return err
	}

	return uc.r.SaveMatchDetails(ctx, details)
}
