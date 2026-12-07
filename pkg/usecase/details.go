package usecase

import (
	"context"
	"errors"

	"fifa-dataset/pkg/football"
)

type (
	// MatchDetailsClient fetches a match's details from the FIFA API.
	MatchDetailsClient interface {
		GetMatchDetails(matchID uint) (football.MatchDetails, error)
	}

	// MatchDetailsRepository saves and looks up match details.
	MatchDetailsRepository interface {
		SaveMatchDetails(ctx context.Context, details football.MatchDetails) error
		GetMatchDetails(ctx context.Context, matchID uint) (football.MatchDetails, error)
	}

	// MatchDetailsReader reads a stored match's details.
	MatchDetailsReader interface {
		GetMatchDetails(ctx context.Context, matchID uint) (football.MatchDetails, error)
	}

	// FetchMatchDetails saves a match's details unless they are already stored.
	FetchMatchDetails struct {
		c MatchDetailsClient
		r MatchDetailsRepository
	}

	// GetMatchDetails reads both team sheets of a stored match.
	GetMatchDetails struct {
		r MatchDetailsReader
	}
)

// NewFetchMatchDetails wires a FetchMatchDetails from its client and repository.
func NewFetchMatchDetails(c MatchDetailsClient, r MatchDetailsRepository) *FetchMatchDetails {
	return &FetchMatchDetails{
		c: c,
		r: r,
	}
}

// NewGetMatchDetails wires a GetMatchDetails from its repository.
func NewGetMatchDetails(r MatchDetailsReader) *GetMatchDetails {
	return &GetMatchDetails{
		r: r,
	}
}

// Execute returns the match's details, or an error wrapping
// football.ErrRecordNotFound when it is unknown.
func (uc GetMatchDetails) Execute(ctx context.Context, matchID uint) (football.MatchDetails, error) {
	return uc.r.GetMatchDetails(ctx, matchID)
}

// Execute fetches and saves the details of a match, skipping the fetch when they
// are already stored.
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
