package season

import (
	"context"

	"almanaque/pkg/football"
)

type (
	// TeamReader reads the teams that played a season.
	TeamReader interface {
		ListSeasonTeams(ctx context.Context, seasonID uint) ([]football.SeasonTeam, error)
	}

	// ListTeams reads the teams that played a season.
	ListTeams struct {
		r TeamReader
	}
)

// NewListTeams wires a ListTeams from its repository.
func NewListTeams(r TeamReader) *ListTeams {
	return &ListTeams{
		r: r,
	}
}

// Execute returns the teams of the season, by group and position.
func (uc ListTeams) Execute(ctx context.Context, seasonID uint) ([]football.SeasonTeam, error) {
	return uc.r.ListSeasonTeams(ctx, seasonID)
}
