package usecase

import (
	"context"

	"fifa-dataset/pkg/football"
)

type (
	// MatchProbabilityReader is what ListMatchProbabilities reads.
	MatchProbabilityReader interface {
		GetSeasonByID(ctx context.Context, seasonID uint) (football.Season, error)
		ListUpcomingMatchRankings(ctx context.Context, seasonID uint) ([]football.MatchProbability, error)
	}

	// ListMatchProbabilities gives the odds of each outcome of a season's
	// upcoming matches from the FIFA ranking of both sides.
	ListMatchProbabilities struct {
		r MatchProbabilityReader
	}
)

// NewListMatchProbabilities wires a ListMatchProbabilities from its repository.
func NewListMatchProbabilities(r MatchProbabilityReader) *ListMatchProbabilities {
	return &ListMatchProbabilities{r: r}
}

// Execute returns the probability of each upcoming match of seasonID in kickoff
// order. A match with a side not decided yet, or a side with no stored ranking,
// is left out rather than given a made-up probability. An unknown season
// returns an error wrapping football.ErrRecordNotFound.
func (uc ListMatchProbabilities) Execute(ctx context.Context, seasonID uint) ([]football.MatchProbability, error) {
	if _, err := uc.r.GetSeasonByID(ctx, seasonID); err != nil {
		return nil, err
	}

	matches, err := uc.r.ListUpcomingMatchRankings(ctx, seasonID)
	if err != nil {
		return nil, err
	}

	for i := range matches {
		matches[i].Probability = football.WinProbability(matches[i].HomePoints, matches[i].AwayPoints)
	}

	return matches, nil
}
