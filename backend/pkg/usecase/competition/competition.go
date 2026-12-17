package competition

import (
	"context"
	"errors"

	"almanaque/pkg/apperr"
	"almanaque/pkg/football"
)

type (
	// Client fetches competitions from the FIFA API.
	Client interface {
		GetCompetition(ctx context.Context, competitionID uint) (football.Competition, error)
	}

	// Repository saves and looks up competitions.
	Repository interface {
		SaveCompetition(ctx context.Context, competition football.Competition) error
		GetCompetitionByID(ctx context.Context, competitionID uint) (football.Competition, error)
	}

	// Lister lists the stored competitions with their counts.
	Lister interface {
		ListCompetitions(ctx context.Context) ([]football.CompetitionSummary, error)
	}

	// FetchCompetition saves a competition unless it is already stored.
	FetchCompetition struct {
		c Client
		r Repository
	}

	// ListCompetitions lists every stored competition with its season, match
	// and goal counts.
	ListCompetitions struct {
		r Lister
	}
)

// NewFetchCompetition wires a FetchCompetition from its client and repository.
func NewFetchCompetition(c Client, r Repository) *FetchCompetition {
	return &FetchCompetition{
		c: c,
		r: r,
	}
}

// NewListCompetitions wires a ListCompetitions from its repository.
func NewListCompetitions(r Lister) *ListCompetitions {
	return &ListCompetitions{
		r: r,
	}
}

// Execute checks the repository first and only fetches and saves the
// competition from the FIFA API when it is not stored yet.
func (uc FetchCompetition) Execute(ctx context.Context, competitionID uint) error {
	if _, err := uc.r.GetCompetitionByID(ctx, competitionID); err == nil {
		return nil
	} else if !errors.Is(err, apperr.ErrRecordNotFound) {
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
