package usecase

import (
	"context"
	"errors"

	"fifa-dataset/pkg/football"
)

type (
	CompetitionClient interface {
		GetCompetition(competitionID uint) (football.Competition, error)
	}

	CompetitionRepository interface {
		SaveCompetition(ctx context.Context, competition football.Competition) error
		GetCompetitionByID(ctx context.Context, competitionID uint) (football.Competition, error)
	}

	FetchCompetition struct {
		c CompetitionClient
		r CompetitionRepository
	}
)

func NewFetchCompetition(c CompetitionClient, r CompetitionRepository) *FetchCompetition {
	return &FetchCompetition{
		c: c,
		r: r,
	}
}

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
