package usecase

import (
	"context"

	"almanaque/pkg/football"
)

type (
	// ThirdPlaceClient fetches the ranking of a season's third-placed teams from
	// the FIFA API.
	ThirdPlaceClient interface {
		GetThirdPlaceStandings(ctx context.Context, seasonID uint) ([]football.Standing, error)
	}

	// ThirdPlaceRepository saves a season's ranking of third-placed teams.
	ThirdPlaceRepository interface {
		SaveThirdPlaceStandings(ctx context.Context, seasonID uint, standings []football.Standing) error
	}

	// ThirdPlaceReader reads a season's stored ranking of third-placed teams.
	ThirdPlaceReader interface {
		ListThirdPlaceStandings(ctx context.Context, seasonID uint) ([]football.ThirdPlaceEntry, error)
	}

	// FetchThirdPlaceStandings saves the ranking of the third-placed teams of a
	// season's groups, for the editions where the best ones advance.
	FetchThirdPlaceStandings struct {
		c ThirdPlaceClient
		r ThirdPlaceRepository
	}

	// ListThirdPlaceStandings reads a season's stored ranking of third-placed
	// teams.
	ListThirdPlaceStandings struct {
		r ThirdPlaceReader
	}
)

// NewFetchThirdPlaceStandings wires a FetchThirdPlaceStandings from its client
// and repository.
func NewFetchThirdPlaceStandings(c ThirdPlaceClient, r ThirdPlaceRepository) *FetchThirdPlaceStandings {
	return &FetchThirdPlaceStandings{
		c: c,
		r: r,
	}
}

// NewListThirdPlaceStandings wires a ListThirdPlaceStandings from its repository.
func NewListThirdPlaceStandings(r ThirdPlaceReader) *ListThirdPlaceStandings {
	return &ListThirdPlaceStandings{
		r: r,
	}
}

// Execute fetches the ranking and replaces the season's stored one. An edition
// FIFA has no ranking for stores nothing.
func (uc FetchThirdPlaceStandings) Execute(ctx context.Context, season football.Season) error {
	standings, err := uc.c.GetThirdPlaceStandings(ctx, season.SeasonID)
	if err != nil {
		return err
	}

	return uc.r.SaveThirdPlaceStandings(ctx, season.SeasonID, withTeams(standings))
}

// Execute returns the stored ranking of a season's third-placed teams, best first.
func (uc ListThirdPlaceStandings) Execute(ctx context.Context, seasonID uint) ([]football.ThirdPlaceEntry, error) {
	return uc.r.ListThirdPlaceStandings(ctx, seasonID)
}
