package usecase

import (
	"context"
	"time"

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

	// Logger reports pipeline progress.
	Logger interface {
		Info(msg string, fields map[string]any)
	}

	// Backfill is the pipeline's entry point: it loads the system data, the competition
	// and each started season (or upcoming one, with WithUpcoming) of a competition.
	Backfill struct {
		statsClient  StatsClient
		logger       Logger
		system       *SystemSetup
		competitions *FetchCompetition
		seasons      *FetchSeason
		// includeUpcoming also loads seasons that have not started yet.
		includeUpcoming bool
	}

	// BackfillOption customizes a Backfill.
	BackfillOption func(*Backfill)
)

// NewBackfill wires a Backfill from the client, repository, season publisher and
// logger it needs. By default it loads only seasons that have started.
func NewBackfill(c BackfillClient, r BackfillRepository, p SeasonEventPublisher, l Logger, opts ...BackfillOption) *Backfill {
	b := &Backfill{
		statsClient:  c,
		logger:       l,
		system:       NewSystemSetup(c, r),
		competitions: NewFetchCompetition(c, r),
		seasons:      NewFetchSeason(c, r, p),
	}

	for _, opt := range opts {
		opt(b)
	}

	return b
}

// Execute is the pipeline's entry point: it loads the system data every
// downstream consumer's FK graph hangs off (countries, confederations), the
// competition, and each started season (or upcoming one, with WithUpcoming) — publishing SEASON_SAVED per season.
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

	stats, err := uc.statsClient.GetStatsByCompetitionID(ctx, competitionID)
	if err != nil {
		return err
	}

	for _, stat := range stats.SeasonStats {
		if !uc.wants(stat) {
			continue
		}

		uc.logger.Info("fetching season data", map[string]any{"season": stat.Name})
		if err := uc.seasons.Execute(ctx, stat.SeasonID); err != nil {
			return err
		}
	}

	return nil
}

// wants reports whether the season is one to load: every started season, and
// the upcoming ones only when WithUpcoming asked for them.
func (uc Backfill) wants(stat football.SeasonStats) bool {
	return uc.includeUpcoming || !stat.StartDate.After(time.Now())
}

// WithUpcoming makes Backfill load seasons that have not started yet, such as
// the Women's World Cup 2027, whose calendar FIFA already publishes. Without
// it, only started seasons are loaded.
func WithUpcoming(include bool) BackfillOption {
	return func(b *Backfill) {
		b.includeUpcoming = include
	}
}
