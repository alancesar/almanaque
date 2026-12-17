package match

import (
	"context"

	"almanaque/pkg/football"
)

type (
	// PlayerEnsurer stores any player in ids that is not stored yet, so
	// match details and timelines referencing them satisfy foreign keys.
	PlayerEnsurer interface {
		Ensure(ctx context.Context, ids []uint) error
	}

	// DetailsClient fetches a match's details from the FIFA API.
	DetailsClient interface {
		GetMatchDetails(ctx context.Context, matchID uint) (football.MatchDetails, error)
	}

	// DetailsRepository checks and saves match details.
	DetailsRepository interface {
		HasMatchDetails(ctx context.Context, matchID uint) (bool, error)
		SaveMatchDetails(ctx context.Context, details football.MatchDetails) error
	}

	// DetailsReader reads a stored match's details.
	DetailsReader interface {
		GetMatchDetails(ctx context.Context, matchID uint) (football.MatchDetails, error)
	}

	// FetchMatchDetails saves a match's details unless they are already stored.
	FetchMatchDetails struct {
		c       DetailsClient
		r       DetailsRepository
		players PlayerEnsurer
	}

	// GetMatchDetails reads both team sheets of a stored match.
	GetMatchDetails struct {
		r DetailsReader
	}
)

// NewFetchMatchDetails wires a FetchMatchDetails from its client and repository.
func NewFetchMatchDetails(c DetailsClient, r DetailsRepository) *FetchMatchDetails {
	return &FetchMatchDetails{
		c: c,
		r: r,
	}
}

// NewGetMatchDetails wires a GetMatchDetails from its repository.
func NewGetMatchDetails(r DetailsReader) *GetMatchDetails {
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
func (uc FetchMatchDetails) WithPlayerFallback(ensure PlayerEnsurer) *FetchMatchDetails {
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

	if uc.players != nil {
		if err := uc.players.Ensure(ctx, matchDetailsPlayerIDs(details)); err != nil {
			return err
		}
	}

	return uc.r.SaveMatchDetails(ctx, details)
}

// matchDetailsPlayerIDs lists every player a match's details point at: the
// team sheets, goals (and the goalkeeper who conceded), bookings and
// substitutions.
func matchDetailsPlayerIDs(details football.MatchDetails) []uint {
	var ids []uint

	for _, team := range []football.TeamSheet{details.HomeTeam, details.AwayTeam} {
		for _, player := range team.Players {
			ids = append(ids, player.PlayerID)
		}

		for _, goal := range team.Goals {
			ids = append(ids, goal.PlayerID)
			ids = appendOptionalID(ids, goal.ConcededGoalkeeperID)
		}

		for _, booking := range team.Bookings {
			ids = appendOptionalID(ids, booking.PlayerID)
		}

		for _, substitution := range team.Substitutions {
			ids = appendOptionalID(ids, substitution.PlayerOffID)
			ids = appendOptionalID(ids, substitution.PlayerOnID)
		}
	}

	return ids
}

func appendOptionalID(ids []uint, id *uint) []uint {
	if id == nil {
		return ids
	}

	return append(ids, *id)
}
