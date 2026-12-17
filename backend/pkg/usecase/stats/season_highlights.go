package stats

import (
	"context"
	"fmt"

	"almanaque/pkg/apperr"
	"almanaque/pkg/football"
)

// powerRankingLimit is how many players a season power ranking category lists.
const (
	powerRankingLimit = 10
)

type (
	// SeasonHighlightsReader reads the fdh-api season statistics behind the
	// team rankings and the power ranking of an edition.
	SeasonHighlightsReader interface {
		ListSeasonTeamStatRanking(ctx context.Context, seasonID uint, metric football.TeamStatMetric) ([]football.TeamStatRankingEntry, error)
		ListSeasonPowerRanking(ctx context.Context, seasonID uint, category string, limit uint) ([]football.SeasonPowerRankingEntry, error)
	}

	// ListSeasonTeamRanking reads a season's team ranking on one metric.
	ListSeasonTeamRanking struct {
		r SeasonHighlightsReader
	}

	// ListSeasonPowerRanking reads the top of a season's power ranking category.
	ListSeasonPowerRanking struct {
		r SeasonHighlightsReader
	}
)

// NewListSeasonTeamRanking wires a ListSeasonTeamRanking from its repository.
func NewListSeasonTeamRanking(r SeasonHighlightsReader) *ListSeasonTeamRanking {
	return &ListSeasonTeamRanking{
		r: r,
	}
}

// NewListSeasonPowerRanking wires a ListSeasonPowerRanking from its repository.
func NewListSeasonPowerRanking(r SeasonHighlightsReader) *ListSeasonPowerRanking {
	return &ListSeasonPowerRanking{
		r: r,
	}
}

// Execute returns the ranking of the season on the metric stored under key. A
// key the API does not serve is apperr.ErrInvalidInput; an edition without
// the metric gets an empty ranking.
func (uc ListSeasonTeamRanking) Execute(ctx context.Context, seasonID uint, key string) (football.TeamStatRanking, error) {
	metric, ok := football.ParseTeamStatMetric(key)
	if !ok {
		return football.TeamStatRanking{}, fmt.Errorf("%w: unknown team ranking %q", apperr.ErrInvalidInput, key)
	}

	raw, err := uc.r.ListSeasonTeamStatRanking(ctx, seasonID, metric)
	if err != nil {
		return football.TeamStatRanking{}, err
	}

	return football.TeamStatRanking{
		Metric:   metric.Key,
		Unit:     metric.Unit,
		PerMatch: metric.PerMatch,
		Entries:  metric.Rank(raw),
	}, nil
}

// Execute returns the top players of the season in a power ranking category;
// an empty category means football.PowerRankingAttacking. A category FIFA does
// not rank is apperr.ErrInvalidInput; an edition FIFA publishes no power
// ranking for (all but the 2026 World Cup) gets an empty list.
func (uc ListSeasonPowerRanking) Execute(ctx context.Context, seasonID uint, category string) (football.SeasonPowerRanking, error) {
	if category == "" {
		category = football.PowerRankingAttacking
	}

	if !football.IsPowerRankingCategory(category) {
		return football.SeasonPowerRanking{}, fmt.Errorf("%w: unknown power ranking category %q", apperr.ErrInvalidInput, category)
	}

	entries, err := uc.r.ListSeasonPowerRanking(ctx, seasonID, category, powerRankingLimit)
	if err != nil {
		return football.SeasonPowerRanking{}, err
	}

	if entries == nil {
		entries = []football.SeasonPowerRankingEntry{}
	}

	return football.SeasonPowerRanking{Category: category, Entries: entries}, nil
}
