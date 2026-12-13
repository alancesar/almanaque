package usecase

import (
	"context"

	"fifa-dataset/pkg/football"
)

type (
	// SeasonStatsRecomputer is what RecomputeSeasonStats needs to persist.
	SeasonStatsRecomputer interface {
		GetSeasonByID(ctx context.Context, seasonID uint) (football.Season, error)
		ListSeasonIDs(ctx context.Context) ([]uint, error)
		RecomputeSeasonStats(ctx context.Context, seasonID uint, force bool) (football.SeasonRecompute, error)
	}

	// RecomputeSeasonStats fills a season's statistics from the matches already
	// stored, for seasons whose FIFA statistics are zero or missing.
	RecomputeSeasonStats struct {
		r SeasonStatsRecomputer
	}
)

// NewRecomputeSeasonStats wires a RecomputeSeasonStats from its repository.
func NewRecomputeSeasonStats(r SeasonStatsRecomputer) *RecomputeSeasonStats {
	return &RecomputeSeasonStats{r: r}
}

// Execute recomputes the statistics of seasonID, or of every stored season
// when seasonID is 0. Without force only what FIFA left empty is filled; with
// it everything derivable is recomputed. An unknown season returns an error
// wrapping football.ErrRecordNotFound.
func (uc RecomputeSeasonStats) Execute(ctx context.Context, seasonID uint, force bool) ([]football.SeasonRecompute, error) {
	ids := []uint{seasonID}

	if seasonID == 0 {
		all, err := uc.r.ListSeasonIDs(ctx)
		if err != nil {
			return nil, err
		}

		ids = all
	} else if _, err := uc.r.GetSeasonByID(ctx, seasonID); err != nil {
		return nil, err
	}

	results := make([]football.SeasonRecompute, 0, len(ids))

	for _, id := range ids {
		result, err := uc.r.RecomputeSeasonStats(ctx, id, force)
		if err != nil {
			return nil, err
		}

		results = append(results, result)
	}

	return results, nil
}
