package usecase

import (
	"context"

	"fifa-dataset/pkg/football"
)

type (
	// StandingClient fetches stage tables from the FIFA API.
	StandingClient interface {
		GetStandings(ctx context.Context, seasonID, stageID uint) ([]football.Standing, error)
	}

	// StandingRepository reads a season's stored stages and saves stage tables.
	StandingRepository interface {
		ListStagesBySeasonID(ctx context.Context, seasonID uint) ([]football.Stage, error)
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

// Execute reads the season's stored stages, then fetches and saves the table
// of every group or league stage. A knockout stage has no table, so it is
// skipped.
func (uc FetchStandings) Execute(ctx context.Context, season football.Season) error {
	stages, err := uc.r.ListStagesBySeasonID(ctx, season.SeasonID)
	if err != nil {
		return err
	}

	for _, stage := range stages {
		if stage.Type != football.GroupStage && stage.Type != football.League {
			continue
		}

		standings, err := uc.c.GetStandings(ctx, season.SeasonID, stage.StageID)
		if err != nil {
			return err
		}

		if err := uc.r.SaveStandings(ctx, withTeams(standings)); err != nil {
			return err
		}
	}

	return nil
}

// Execute returns the stored group tables of a season, each ordered by position.
func (uc GetGroupStandings) Execute(ctx context.Context, seasonID uint) ([]football.GroupStanding, error) {
	return uc.r.ListGroupStandings(ctx, seasonID)
}

// withTeams drops the lines of a team that is not decided yet: FIFA lists a
// playoff berth under a label such as "A4 - PO 1 (AUT/SLV)" instead of a team
// ID, which maps to team 0 and has no team row to reference.
func withTeams(standings []football.Standing) []football.Standing {
	kept := make([]football.Standing, 0, len(standings))

	for _, s := range standings {
		if s.TeamID != 0 {
			kept = append(kept, s)
		}
	}

	return kept
}
