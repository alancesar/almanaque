package usecase

import (
	"context"
	"errors"

	"fifa-dataset/pkg/football"
)

type (
	// CompetitionClient fetches competitions from the FIFA API.
	CompetitionClient interface {
		GetCompetition(competitionID uint) (football.Competition, error)
	}

	// CompetitionRepository saves and looks up competitions.
	CompetitionRepository interface {
		SaveCompetition(ctx context.Context, competition football.Competition) error
		GetCompetitionByID(ctx context.Context, competitionID uint) (football.Competition, error)
	}

	// FetchCompetition saves a competition unless it is already stored.
	FetchCompetition struct {
		c CompetitionClient
		r CompetitionRepository
	}
)

// NewFetchCompetition wires a FetchCompetition from its client and repository.
func NewFetchCompetition(c CompetitionClient, r CompetitionRepository) *FetchCompetition {
	return &FetchCompetition{
		c: c,
		r: r,
	}
}

// Execute fetches the competition and saves it if it is not stored yet.
func (uc FetchCompetition) Execute(ctx context.Context, competitionID uint) error {
	competition, err := uc.c.GetCompetition(competitionID)
	if err != nil {
		return err
	}

	if _, err := uc.r.GetCompetitionByID(ctx, competitionID); err == nil {
		return nil
	} else if !errors.Is(err, football.ErrRecordNotFound) {
		return err
	}

	if err := uc.r.SaveCompetition(ctx, competition); err != nil {
		return err
	}

	return nil
}
