package usecase

import (
	"context"

	"almanaque/pkg/football"
)

type (
	// SeasonTeamStatsReader reads the raw fdh-api season statistics of every
	// team for a set of metrics.
	SeasonTeamStatsReader interface {
		ListSeasonTeamStats(ctx context.Context, seasonID uint, metrics []football.TeamStatMetric) (map[string][]football.TeamStatRankingEntry, error)
	}

	// ListSeasonTeamProfiles reads the profile of every team of an edition.
	ListSeasonTeamProfiles struct {
		r SeasonTeamStatsReader
	}
)

// NewListSeasonTeamProfiles wires a ListSeasonTeamProfiles from its repository.
func NewListSeasonTeamProfiles(r SeasonTeamStatsReader) *ListSeasonTeamProfiles {
	return &ListSeasonTeamProfiles{
		r: r,
	}
}

// Execute returns the profile of every team FIFA has statistics for in the
// season, with each metric's rank among the teams that have it. An edition
// without statistics gets an empty list.
func (uc ListSeasonTeamProfiles) Execute(ctx context.Context, seasonID uint) ([]football.TeamProfile, error) {
	metrics := make([]football.TeamStatMetric, 0)

	for _, m := range football.TeamStatMetrics() {
		if m.Group != "" {
			metrics = append(metrics, m)
		}
	}

	raw, err := uc.r.ListSeasonTeamStats(ctx, seasonID, metrics)
	if err != nil {
		return nil, err
	}

	return football.BuildTeamProfiles(raw), nil
}
