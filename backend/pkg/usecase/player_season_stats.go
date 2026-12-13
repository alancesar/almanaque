package usecase

import (
	"context"
	"fmt"

	"fifa-dataset/pkg/football"
)

type (
	// PlayerSeasonStatsReader reads the fdh-api statistics a player has per
	// edition and the season rankings built from them.
	PlayerSeasonStatsReader interface {
		ListPlayerSeasonStatistics(ctx context.Context, playerID uint) ([]football.PlayerSeasonStatistics, error)
		ListSeasonPlayerStatRanking(ctx context.Context, seasonID uint, metric football.StatMetric) ([]football.PlayerStatRankingEntry, error)
	}

	// GetPlayerSeasonStats reads a player's statistics per edition.
	GetPlayerSeasonStats struct {
		r          PlayerSeasonStatsReader
		visibility HiddenSeasons
	}

	// ListSeasonPlayerRanking reads a season's ranking on one metric.
	ListSeasonPlayerRanking struct {
		r PlayerSeasonStatsReader
	}
)

// NewGetPlayerSeasonStats wires a GetPlayerSeasonStats from its repository and
// season visibility.
func NewGetPlayerSeasonStats(r PlayerSeasonStatsReader, visibility HiddenSeasons) *GetPlayerSeasonStats {
	return &GetPlayerSeasonStats{
		r:          r,
		visibility: visibility,
	}
}

// NewListSeasonPlayerRanking wires a ListSeasonPlayerRanking from its repository.
func NewListSeasonPlayerRanking(r PlayerSeasonStatsReader) *ListSeasonPlayerRanking {
	return &ListSeasonPlayerRanking{
		r: r,
	}
}

// Execute returns the player's statistics, newest edition first, without the
// editions the public API hides, each with its counting metrics per 90
// minutes. A player with no statistics gets an empty list, not an error.
func (uc GetPlayerSeasonStats) Execute(ctx context.Context, playerID uint) ([]football.PlayerSeasonStatistics, error) {
	seasons, err := uc.r.ListPlayerSeasonStatistics(ctx, playerID)
	if err != nil {
		return nil, err
	}

	hidden, err := uc.visibility.Hidden(ctx)
	if err != nil {
		return nil, err
	}

	shown := make([]football.PlayerSeasonStatistics, 0, len(seasons))

	for _, season := range seasons {
		if _, isHidden := hidden[season.SeasonID]; isHidden {
			continue
		}

		season.Per90 = football.Per90Statistics(season.Statistics, season.MinutesPlayed)
		shown = append(shown, season)
	}

	return shown, nil
}

// Execute returns the ranking of the season on the metric stored under key.
// A key the API does not serve is football.ErrInvalidInput. Entries carry
// their position, and a per-90 value for a counting metric once the player has
// football.MinMinutesForPer90Ranking minutes.
func (uc ListSeasonPlayerRanking) Execute(ctx context.Context, seasonID uint, key string) (football.PlayerStatRanking, error) {
	metric, ok := football.ParseStatMetric(key)
	if !ok {
		return football.PlayerStatRanking{}, fmt.Errorf("%w: unknown ranking %q", football.ErrInvalidInput, key)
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
