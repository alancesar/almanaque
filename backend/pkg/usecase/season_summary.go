package usecase

import (
	"context"
	"fmt"

	"fifa-dataset/pkg/football"
)

type (
	// SeasonSummaryClient fetches what FIFA says about a finished or running
	// season: its winner and its aggregate statistics. Host teams come from
	// the season payload already carried in the event chain.
	SeasonSummaryClient interface {
		GetSeasonChampionID(ctx context.Context, seasonID uint) (*uint, error)
		GetStatsByCompetitionID(ctx context.Context, competitionID uint) (football.CompetitionStats, error)
	}

	// SeasonSummaryRepository saves a season's hosts, champion and statistics.
	SeasonSummaryRepository interface {
		SaveSeasonHostTeams(ctx context.Context, seasonID uint, teamIDs []uint) error
		SaveSeasonChampion(ctx context.Context, seasonID, teamID uint) error
		SaveSeasonStats(ctx context.Context, stats football.SeasonStats) error
	}

	// FetchSeasonSummary saves a season's hosts, champion and statistics. It
	// runs once the season's matches are stored, since the hosts and the
	// champion are teams that only exist from then on.
	FetchSeasonSummary struct {
		c SeasonSummaryClient
		r SeasonSummaryRepository
	}
)

// NewFetchSeasonSummary wires a FetchSeasonSummary from its client and repository.
func NewFetchSeasonSummary(c SeasonSummaryClient, r SeasonSummaryRepository) *FetchSeasonSummary {
	return &FetchSeasonSummary{
		c: c,
		r: r,
	}
}

// Execute saves the host teams carried in season, then fetches and saves the
// champion (when FIFA names one) and aggregate statistics of the season.
// Saving is idempotent, so running it again only refreshes what changed.
func (uc FetchSeasonSummary) Execute(ctx context.Context, season football.Season) error {
	if err := uc.r.SaveSeasonHostTeams(ctx, season.SeasonID, season.HostTeams); err != nil {
		return err
	}

	championID, err := uc.c.GetSeasonChampionID(ctx, season.SeasonID)
	if err != nil {
		return err
	}

	if championID != nil {
		if err := uc.r.SaveSeasonChampion(ctx, season.SeasonID, *championID); err != nil {
			return err
		}
	}

	stats, err := uc.c.GetStatsByCompetitionID(ctx, season.CompetitionID)
	if err != nil {
		return err
	}

	for _, s := range stats.SeasonStats {
		if s.SeasonID != season.SeasonID {
			continue
		}

		return uc.r.SaveSeasonStats(ctx, s)
	}

	return fmt.Errorf("%w: statistics of season_id %d", football.ErrRecordNotFound, season.SeasonID)
}
