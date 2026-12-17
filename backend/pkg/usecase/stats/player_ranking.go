package stats

import (
	"context"
	"fmt"

	"almanaque/pkg/apperr"
	"almanaque/pkg/football"
)

type (
	// PlayerRankingReader reads a season's player rankings built from fdh-api
	// statistics.
	PlayerRankingReader interface {
		ListSeasonPlayerStatRanking(ctx context.Context, seasonID uint, metric football.StatMetric) ([]football.PlayerStatRankingEntry, error)
	}

	// ListSeasonPlayerRanking reads a season's ranking on one metric.
	ListSeasonPlayerRanking struct {
		r PlayerRankingReader
	}
)

// NewListSeasonPlayerRanking wires a ListSeasonPlayerRanking from its repository.
func NewListSeasonPlayerRanking(r PlayerRankingReader) *ListSeasonPlayerRanking {
	return &ListSeasonPlayerRanking{
		r: r,
	}
}

// Execute returns the ranking of the season on the metric stored under key.
// A key the API does not serve is apperr.ErrInvalidInput. Entries carry
// their position, and a per-90 value for a counting metric once the player has
// football.MinMinutesForPer90Ranking minutes.
func (uc ListSeasonPlayerRanking) Execute(ctx context.Context, seasonID uint, key string) (football.PlayerStatRanking, error) {
	metric, ok := football.ParseStatMetric(key)
	if !ok {
		return football.PlayerStatRanking{}, fmt.Errorf("%w: unknown ranking %q", apperr.ErrInvalidInput, key)
	}

	entries, err := uc.r.ListSeasonPlayerStatRanking(ctx, seasonID, metric)
	if err != nil {
		return football.PlayerStatRanking{}, err
	}

	for i := range entries {
		entries[i].Rank = uint(i + 1)

		if metric.Counting && entries[i].MinutesPlayed >= football.MinMinutesForPer90Ranking {
			per90 := entries[i].Value / entries[i].MinutesPlayed * 90
			entries[i].Per90 = &per90
		}
	}

	return football.PlayerStatRanking{Metric: metric.Key, Unit: metric.Unit, Entries: entries}, nil
}
