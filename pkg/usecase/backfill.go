package usecase

import (
	"context"
	"time"

	"fifa-dataset/pkg/football"
)

type (
	StatsClient interface {
		GetStatsByCompetitionID(competitionID uint) (football.CompetitionStats, error)
	}

	BackfillClient interface {
		SystemClient
		CompetitionClient
		StatsClient
		SeasonClient
	}

	BackfillRepository interface {
		SystemRepository
		CompetitionRepository
		SeasonRepository
	}

	Logger interface {
		Info(msg string, fields map[string]any)
	}

	Backfill struct {
		statsClient  StatsClient
		logger       Logger
		system       *SystemSetup
		competitions *FetchCompetition
		seasons      *FetchSeason
	}
)

func NewBackfill(c BackfillClient, r BackfillRepository, p SeasonEventPublisher, l Logger) *Backfill {
	return &Backfill{
		statsClient:  c,
		logger:       l,
		system:       NewSystemSetup(c, r),
		competitions: NewFetchCompetition(c, r),
		seasons:      NewFetchSeason(c, r, p),
	}
}

// Execute is the pipeline's entry point: it loads the system data every
// downstream consumer's FK graph hangs off (countries, confederations), the
// competition, and each past season — publishing SEASON_SAVED per season.
// Everything after that (stages, groups, stadiums, squads, matches, details)
// runs in cmd/consumer, driven by the event chain.
func (uc Backfill) Execute(ctx context.Context, competitionID uint) error {
	uc.logger.Info("fetching system data", nil)
	if err := uc.system.Execute(ctx); err != nil {
		return err
	}

	uc.logger.Info("fetching competition data", nil)
	if err := uc.competitions.Execute(ctx, competitionID); err != nil {
		return err
	}

	stats, err := uc.statsClient.GetStatsByCompetitionID(competitionID)
	if err != nil {
		return err
	}

	for _, stat := range stats.SeasonStats {
		if stat.StartDate.After(time.Now()) {
			continue
		}

		uc.logger.Info("fetching season data", map[string]any{"season": stat.Name})
		if err := uc.seasons.Execute(ctx, stat.SeasonID); err != nil {
			return err
		}
	}

	return nil
}
