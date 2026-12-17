package player

import (
	"context"

	"almanaque/pkg/football"
)

type (
	// SeasonStatsReader reads the fdh-api statistics a player has per edition.
	SeasonStatsReader interface {
		ListPlayerSeasonStatistics(ctx context.Context, playerID uint) ([]football.PlayerSeasonStatistics, error)
	}

	// HiddenSeasons lists the seasons the public API must not show.
	HiddenSeasons interface {
		Hidden(ctx context.Context) (map[uint]struct{}, error)
	}

	// GetPlayerSeasonStats reads a player's statistics per edition.
	GetPlayerSeasonStats struct {
		r          SeasonStatsReader
		visibility HiddenSeasons
	}
)

// NewGetPlayerSeasonStats wires a GetPlayerSeasonStats from its repository and
// season visibility.
func NewGetPlayerSeasonStats(r SeasonStatsReader, visibility HiddenSeasons) *GetPlayerSeasonStats {
	return &GetPlayerSeasonStats{
		r:          r,
		visibility: visibility,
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
