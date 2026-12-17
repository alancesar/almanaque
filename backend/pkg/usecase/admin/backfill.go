package admin

import (
	"context"
	"errors"

	"almanaque/pkg/apperr"
	"almanaque/pkg/event"
	"almanaque/pkg/football"
	"almanaque/pkg/usecase/competition"
	"almanaque/pkg/usecase/season"
)

type (
	// StatsClient fetches a competition's per-season statistics.
	StatsClient interface {
		GetStatsByCompetitionID(ctx context.Context, competitionID uint) (football.CompetitionStats, error)
	}

	// BackfillClient is everything Backfill needs from the FIFA API.
	BackfillClient interface {
		SystemClient
		competition.Client
		StatsClient
		season.Client
	}

	// BackfillRepository is everything Backfill needs to persist.
	BackfillRepository interface {
		SystemRepository
		competition.Repository
		season.Repository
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
	// decided by season.Visibility, not here.
	Backfill struct {
		statsClient  StatsClient
		seasonClient season.Client
		steps        IngestionStepSeeder
		logger       Logger
		system       *SystemSetup
		competitions *competition.FetchCompetition
		seasons      *season.FetchSeason
	}
)

// NewBackfill wires a Backfill from the client, repository, season publisher and
// logger it needs.
func NewBackfill(c BackfillClient, r BackfillRepository, p season.EventPublisher, l Logger) *Backfill {
	return &Backfill{
		statsClient:  c,
		seasonClient: c,
		logger:       l,
		system:       NewSystemSetup(c, r),
		competitions: competition.NewFetchCompetition(c, r),
		seasons:      season.NewFetchSeason(c, r, p),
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
// runs in cmd/worker, driven by the event chain.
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

	seasons, err := uc.fetchSeasons(ctx, stats.SeasonStats)
	if err != nil {
		return err
	}

	if err := uc.seedSteps(ctx, seasons); err != nil {
		return err
	}

	for _, s := range seasons {
		uc.logger.Info(ctx, "saving season data", map[string]any{"season": s.Name})
		if err := uc.seasons.Store(ctx, s); err != nil {
			return err
		}
	}

	return nil
}

// fetchSeasons loads the details of every season the statistics list. A season
// FIFA has no details for is skipped, so it neither fails the run nor leaves
// steps that would never finish.
func (uc Backfill) fetchSeasons(ctx context.Context, stats []football.SeasonStats) ([]football.Season, error) {
	seasons := make([]football.Season, 0, len(stats))

	for _, stat := range stats {
		uc.logger.Info(ctx, "fetching season data", map[string]any{"season": stat.Name})

		s, err := uc.seasonClient.GetSeason(ctx, stat.SeasonID)
		if errors.Is(err, apperr.ErrRecordNotFound) {
			uc.logger.Info(ctx, "skipping season without details", map[string]any{"season": stat.Name, "season_id": stat.SeasonID})
			continue
		}

		if err != nil {
			return nil, err
		}

		seasons = append(seasons, s)
	}

	return seasons, nil
}

// seedSteps records the steps of every season of the run ctx carries, before any
// season is published, so the run cannot end while a season is still to start.
func (uc Backfill) seedSteps(ctx context.Context, seasons []football.Season) error {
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
