package usecase

import (
	"context"
	"errors"

	"fifa-dataset/pkg/football"
)

type (
	// CompetitionClient fetches competitions from the FIFA API.
	CompetitionClient interface {
		GetCompetition(ctx context.Context, competitionID uint) (football.Competition, error)
	}

	// CompetitionRepository saves and looks up competitions.
	CompetitionRepository interface {
		SaveCompetition(ctx context.Context, competition football.Competition) error
		GetCompetitionByID(ctx context.Context, competitionID uint) (football.Competition, error)
	}

	// CompetitionLister lists the stored competitions with their counts.
	CompetitionLister interface {
		ListCompetitions(ctx context.Context) ([]football.CompetitionSummary, error)
	}

	// FetchCompetition saves a competition unless it is already stored.
	FetchCompetition struct {
		c CompetitionClient
		r CompetitionRepository
	}

	// ListCompetitions lists every stored competition with its season, match
	// and goal counts.
	ListCompetitions struct {
		r CompetitionLister
	}
)

// NewFetchCompetition wires a FetchCompetition from its client and repository.
func NewFetchCompetition(c CompetitionClient, r CompetitionRepository) *FetchCompetition {
	return &FetchCompetition{
		c: c,
		r: r,
	}
}

// NewListCompetitions wires a ListCompetitions from its repository.
func NewListCompetitions(r CompetitionLister) *ListCompetitions {
	return &ListCompetitions{
		r: r,
	}
}

// Execute checks the repository first and only fetches and saves the
// competition from the FIFA API when it is not stored yet.
func (uc FetchCompetition) Execute(ctx context.Context, competitionID uint) error {
	if _, err := uc.r.GetCompetitionByID(ctx, competitionID); err == nil {
		return nil
	} else if !errors.Is(err, football.ErrRecordNotFound) {
		return err
	}

	competition, err := uc.c.GetCompetition(ctx, competitionID)
	if err != nil {
		return err
	}

	return uc.r.SaveCompetition(ctx, competition)
}

// Execute returns the stored competitions, ordered by name.
func (uc ListCompetitions) Execute(ctx context.Context) ([]football.CompetitionSummary, error) {
	return uc.r.ListCompetitions(ctx)
}
