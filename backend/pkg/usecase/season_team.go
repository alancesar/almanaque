package usecase

import (
	"context"

	"fifa-dataset/pkg/football"
)

type (
	// SeasonTeamReader reads the teams that played a season.
	SeasonTeamReader interface {
		ListSeasonTeams(ctx context.Context, seasonID uint) ([]football.SeasonTeam, error)
	}

	// ListTeams reads the teams that played a season.
	ListTeams struct {
		r SeasonTeamReader
	}
)

// NewListTeams wires a ListTeams from its repository.
func NewListTeams(r SeasonTeamReader) *ListTeams {
	return &ListTeams{
		r: r,
	}
}

// Execute returns the teams of the season, by group and position.
func (uc ListTeams) Execute(ctx context.Context, seasonID uint) ([]football.SeasonTeam, error) {
	return uc.r.ListSeasonTeams(ctx, seasonID)
}
