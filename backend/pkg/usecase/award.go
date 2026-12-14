package usecase

import (
	"context"
	"strings"

	"almanaque/pkg/football"
)

const (
	minSearchLength = 2
)

type (
	// AwardClient fetches a season's individual awards from the FIFA API.
	AwardClient interface {
		GetSeasonAwards(ctx context.Context, seasonID uint) ([]football.SeasonAward, error)
	}

	// AwardRepository saves a season's individual awards.
	AwardRepository interface {
		SaveSeasonAwards(ctx context.Context, awards []football.SeasonAward) error
	}

	// AwardReader reads stored individual awards.
	AwardReader interface {
		ListAwards(ctx context.Context) ([]football.AwardEntry, error)
		ListSeasonAwards(ctx context.Context, seasonID uint) ([]football.AwardEntry, error)
	}

	// PlayerReader reads players and their awards.
	PlayerReader interface {
		GetPlayerProfile(ctx context.Context, playerID uint) (football.PlayerProfile, error)
		SearchPlayers(ctx context.Context, query string) ([]football.Player, error)
	}

	// FetchSeasonAwards saves the individual awards of a season.
	FetchSeasonAwards struct {
		c       AwardClient
		r       AwardRepository
		players *EnsurePlayers
	}

	// ListAwards reads every stored individual award.
	ListAwards struct {
		r AwardReader
	}

	// ListSeasonAwards reads the stored individual awards of a season.
	ListSeasonAwards struct {
		r AwardReader
	}

	// GetPlayerProfile reads a player with the awards won.
	GetPlayerProfile struct {
		r PlayerReader
	}

	// SearchPlayers finds players by name.
	SearchPlayers struct {
		r PlayerReader
	}
)

// NewFetchSeasonAwards wires a FetchSeasonAwards from its client and repository.
func NewFetchSeasonAwards(c AwardClient, r AwardRepository) *FetchSeasonAwards {
	return &FetchSeasonAwards{
		c: c,
		r: r,
	}
}

// NewListAwards wires a ListAwards from its repository.
func NewListAwards(r AwardReader) *ListAwards {
	return &ListAwards{
		r: r,
	}
}

// NewListSeasonAwards wires a ListSeasonAwards from its repository.
func NewListSeasonAwards(r AwardReader) *ListSeasonAwards {
	return &ListSeasonAwards{
		r: r,
	}
}

// NewGetPlayerProfile wires a GetPlayerProfile from its repository.
func NewGetPlayerProfile(r PlayerReader) *GetPlayerProfile {
	return &GetPlayerProfile{
		r: r,
	}
}

// NewSearchPlayers wires a SearchPlayers from its repository.
func NewSearchPlayers(r PlayerReader) *SearchPlayers {
	return &SearchPlayers{
		r: r,
	}
}

// WithPlayerFallback returns a FetchSeasonAwards that first saves, through ensure, the
// players its payload references that the squads left out.
func (uc FetchSeasonAwards) WithPlayerFallback(ensure *EnsurePlayers) *FetchSeasonAwards {
	uc.players = ensure

	return &uc
}

// Execute fetches and saves the individual awards of the season. Editions
// without awards (the FIFA payload is empty or lists only team awards) save
// nothing.
func (uc FetchSeasonAwards) Execute(ctx context.Context, season football.Season) error {
	awards, err := uc.c.GetSeasonAwards(ctx, season.SeasonID)
	if err != nil {
		return err
	}

	ids := make([]uint, len(awards))
	for i, award := range awards {
		ids[i] = award.PlayerID
	}

	if err := uc.players.Execute(ctx, ids); err != nil {
		return err
	}

	return uc.r.SaveSeasonAwards(ctx, awards)
}

// Execute returns every stored award, newest edition first.
func (uc ListAwards) Execute(ctx context.Context) ([]football.AwardEntry, error) {
	return uc.r.ListAwards(ctx)
}

// Execute returns the stored awards of a season.
func (uc ListSeasonAwards) Execute(ctx context.Context, seasonID uint) ([]football.AwardEntry, error) {
	return uc.r.ListSeasonAwards(ctx, seasonID)
}

// Execute returns the player and every award won.
func (uc GetPlayerProfile) Execute(ctx context.Context, playerID uint) (football.PlayerProfile, error) {
	return uc.r.GetPlayerProfile(ctx, playerID)
}

// Execute returns the players whose name contains query. A query shorter than
// two characters matches half the table and returns nothing.
func (uc SearchPlayers) Execute(ctx context.Context, query string) ([]football.Player, error) {
	query = strings.TrimSpace(query)
	if len([]rune(query)) < minSearchLength {
		return nil, nil
	}

	return uc.r.SearchPlayers(ctx, query)
}
