package season

import (
	"context"
	"fmt"

	"almanaque/pkg/apperr"
	"almanaque/pkg/football"
)

type (
	// SummaryClient fetches what FIFA says about a finished or running
	// season: its winner and its aggregate statistics. Host teams come from
	// the season payload already carried in the event chain.
	SummaryClient interface {
		GetSeasonChampionID(ctx context.Context, seasonID uint) (*uint, error)
		GetStatsByCompetitionID(ctx context.Context, competitionID uint) (football.CompetitionStats, error)
	}

	// SummaryRepository saves a season's hosts, champion and statistics.
	SummaryRepository interface {
		SaveSeasonHostTeams(ctx context.Context, seasonID uint, teamIDs []uint) error
		SaveSeasonChampion(ctx context.Context, seasonID, teamID uint) error
		SaveSeasonStats(ctx context.Context, stats football.SeasonStats) error
	}

	// FetchSeasonSummary saves a season's hosts, champion and statistics. It
	// runs once the season's matches are stored, since the hosts and the
	// champion are teams that only exist from then on.
	FetchSeasonSummary struct {
		c SummaryClient
		r SummaryRepository
	}
)

// NewFetchSeasonSummary wires a FetchSeasonSummary from its client and repository.
func NewFetchSeasonSummary(c SummaryClient, r SummaryRepository) *FetchSeasonSummary {
	return &FetchSeasonSummary{
		c: c,
		r: r,
	}
}

// Execute saves the host teams carried in s, then fetches and saves the
// champion (when FIFA names one) and aggregate statistics of the season.
// Saving is idempotent, so running it again only refreshes what changed.
func (uc FetchSeasonSummary) Execute(ctx context.Context, s football.Season) error {
	if err := uc.r.SaveSeasonHostTeams(ctx, s.SeasonID, s.HostTeams); err != nil {
		return err
	}

	championID, err := uc.c.GetSeasonChampionID(ctx, s.SeasonID)
	if err != nil {
		return err
	}

	if championID != nil {
		if err := uc.r.SaveSeasonChampion(ctx, s.SeasonID, *championID); err != nil {
			return err
		}
	}

	stats, err := uc.c.GetStatsByCompetitionID(ctx, s.CompetitionID)
	if err != nil {
		return err
	}

	for _, st := range stats.SeasonStats {
		if st.SeasonID != s.SeasonID {
			continue
		}

		return uc.r.SaveSeasonStats(ctx, st)
	}

	return fmt.Errorf("%w: statistics of season_id %d", apperr.ErrRecordNotFound, s.SeasonID)
}
