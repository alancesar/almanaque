package usecase

import (
	"context"

	"fifa-dataset/pkg/event"
	"fifa-dataset/pkg/football"
)

type (
	// StatsClient fetches a competition's per-season statistics.
	StatsClient interface {
		GetStatsByCompetitionID(ctx context.Context, competitionID uint) (football.CompetitionStats, error)
	}

	// BackfillClient is everything Backfill needs from the FIFA API.
	BackfillClient interface {
		SystemClient
		CompetitionClient
		StatsClient
		SeasonClient
	}

	// BackfillRepository is everything Backfill needs to persist.
	BackfillRepository interface {
		SystemRepository
		CompetitionRepository
		SeasonRepository
	}

	// IngestionStepSeeder records, for an ingestion run, every step of every
	// season as pending before the first season is published.
	IngestionStepSeeder interface {
		SeedIngestionSteps(ctx context.Context, runID uint, seasonIDs []uint) error
	}

	// Logger reports pipeline progress.
	Logger interface {
		Info(ctx context.Context, msg string, fields map[string]any)
	}

	// Backfill is the pipeline's entry point: it loads the system data, the competition
	// and each of its seasons, upcoming ones included. What the public API shows is
	// decided by SeasonVisibility, not here.
	Backfill struct {
		statsClient  StatsClient
		steps        IngestionStepSeeder
		logger       Logger
		system       *SystemSetup
		competitions *FetchCompetition
		seasons      *FetchSeason
	}
)

// NewBackfill wires a Backfill from the client, repository, season publisher and
// logger it needs.
func NewBackfill(c BackfillClient, r BackfillRepository, p SeasonEventPublisher, l Logger) *Backfill {
	return &Backfill{
		statsClient:  c,
		logger:       l,
		system:       NewSystemSetup(c, r),
		competitions: NewFetchCompetition(c, r),
		seasons:      NewFetchSeason(c, r, p),
	}
}

// WithSteps returns a Backfill that, when the context carries an ingestion run,
// seeds the steps of its seasons through steps.
func (uc Backfill) WithSteps(steps IngestionStepSeeder) *Backfill {
	uc.steps = steps

	return &uc
}

// Execute is the pipeline's entry point: it loads the system data every
// downstream consumer's FK graph hangs off (countries, confederations), the
// competition, and each of its seasons, upcoming ones included — publishing SEASON_SAVED per season.
// Everything after that (stages, groups, stadiums, squads, matches, details)
// runs in cmd/consumer, driven by the event chain.
func (uc Backfill) Execute(ctx context.Context, competitionID uint) error {
	uc.logger.Info(ctx, "fetching system data", nil)
	if err := uc.system.Execute(ctx); err != nil {
		return err
	}

	uc.logger.Info(ctx, "fetching competition data", nil)
	if err := uc.competitions.Execute(ctx, competitionID); err != nil {
		return err
	}

	stats, err := uc.statsClient.GetStatsByCompetitionID(ctx, competitionID)
	if err != nil {
		return err
	}

	if err := uc.seedSteps(ctx, stats.SeasonStats); err != nil {
		return err
	}

	for _, stat := range stats.SeasonStats {
		uc.logger.Info(ctx, "fetching season data", map[string]any{"season": stat.Name})
		if err := uc.seasons.Execute(ctx, stat.SeasonID); err != nil {
			return err
		}
	}

	return nil
}

// seedSteps records the steps of every season of the run ctx carries, before any
// season is published, so the run cannot end while a season is still to start.
func (uc Backfill) seedSteps(ctx context.Context, seasons []football.SeasonStats) error {
	runID := event.RunIDFrom(ctx)
	if runID == 0 || uc.steps == nil {
		return nil
	}

	ids := make([]uint, len(seasons))
	for i, s := range seasons {
		ids[i] = s.SeasonID
	}

	return uc.steps.SeedIngestionSteps(ctx, runID, ids)
}
