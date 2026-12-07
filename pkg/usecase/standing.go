package usecase

import (
	"context"

	"fifa-dataset/pkg/football"
)

type (
	// StandingClient fetches a season's stages and their tables from the FIFA API.
	StandingClient interface {
		GetStagesBySeasonID(seasonID uint) ([]football.Stage, error)
		GetStandings(seasonID, stageID uint) ([]football.Standing, error)
	}

	// StandingRepository saves stage tables.
	StandingRepository interface {
		SaveStandings(ctx context.Context, standings []football.Standing) error
	}

	// StandingReader reads a season's stored group tables.
	StandingReader interface {
		ListGroupStandings(ctx context.Context, seasonID uint) ([]football.GroupStanding, error)
	}

	// FetchStandings saves the table of every group or league stage of a season.
	FetchStandings struct {
		c StandingClient
		r StandingRepository
	}

	// GetGroupStandings reads a season's stored group tables.
	GetGroupStandings struct {
		r StandingReader
	}
)

// NewFetchStandings wires a FetchStandings from its client and repository.
func NewFetchStandings(c StandingClient, r StandingRepository) *FetchStandings {
	return &FetchStandings{
		c: c,
		r: r,
	}
}

// NewGetGroupStandings wires a GetGroupStandings from its repository.
func NewGetGroupStandings(r StandingReader) *GetGroupStandings {
	return &GetGroupStandings{
		r: r,
	}
}

// Execute fetches and saves the table of every group or league stage of the
// season. A knockout stage has no table, so it is skipped.
func (uc FetchStandings) Execute(ctx context.Context, season football.Season) error {
	stages, err := uc.c.GetStagesBySeasonID(season.SeasonID)
	if err != nil {
		return err
	}

	for _, stage := range stages {
		if stage.Type != football.GroupStage && stage.Type != football.League {
			continue
		}

		standings, err := uc.c.GetStandings(season.SeasonID, stage.StageID)
		if err != nil {
			return err
		}

		if err := uc.r.SaveStandings(ctx, standings); err != nil {
			return err
		}
	}

	return nil
}

// Execute returns the stored group tables of a season, each ordered by position.
func (uc GetGroupStandings) Execute(ctx context.Context, seasonID uint) ([]football.GroupStanding, error) {
	return uc.r.ListGroupStandings(ctx, seasonID)
}
