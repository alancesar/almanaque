package usecase

import (
	"context"

	"almanaque/pkg/football"
)

type (
	// MatchDetailsClient fetches a match's details from the FIFA API.
	MatchDetailsClient interface {
		GetMatchDetails(ctx context.Context, matchID uint) (football.MatchDetails, error)
	}

	// MatchDetailsRepository checks and saves match details.
	MatchDetailsRepository interface {
		HasMatchDetails(ctx context.Context, matchID uint) (bool, error)
		SaveMatchDetails(ctx context.Context, details football.MatchDetails) error
	}

	// MatchDetailsReader reads a stored match's details.
	MatchDetailsReader interface {
		GetMatchDetails(ctx context.Context, matchID uint) (football.MatchDetails, error)
	}

	// FetchMatchDetails saves a match's details unless they are already stored.
	FetchMatchDetails struct {
		c       MatchDetailsClient
		r       MatchDetailsRepository
		players *EnsurePlayers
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

// WithPlayerFallback returns a FetchMatchDetails that first saves, through ensure, the
// players its payload references that the squads left out.
func (uc FetchMatchDetails) WithPlayerFallback(ensure *EnsurePlayers) *FetchMatchDetails {
	uc.players = ensure

	return &uc
}

// Execute fetches and saves the details of a match, skipping the fetch when they
// are already stored.
func (uc FetchMatchDetails) Execute(ctx context.Context, matchID uint) error {
	exists, err := uc.r.HasMatchDetails(ctx, matchID)
	if err != nil {
		return err
	}

	if exists {
		return nil
	}

	details, err := uc.c.GetMatchDetails(ctx, matchID)
	if err != nil {
		return err
	}

	if err := uc.players.Execute(ctx, matchDetailsPlayerIDs(details)); err != nil {
		return err
	}

	return uc.r.SaveMatchDetails(ctx, details)
}
