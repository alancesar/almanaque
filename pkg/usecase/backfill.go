package usecase

import (
	"context"
	"fifa-dataset/pkg/football"
	"time"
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
		StageClient
		GroupClient
		StadiumClient
		SquadClient
		MatchClient
	}

	BackfillRepository interface {
		SystemRepository
		CompetitionRepository
		SeasonRepository
		StageRepository
		GroupRepository
		StadiumRepository
		SquadRepository
		MatchRepository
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
		stages       *FetchStages
		groups       *FetchGroups
		stadiums     *FetchStadiums
		squads       *FetchSquads
		matches      *FetchMatches
	}
)

func NewBackfill(c BackfillClient, r BackfillRepository, p MatchEventPublisher, l Logger) *Backfill {
	return &Backfill{
		statsClient:  c,
		logger:       l,
		system:       NewSystemSetup(c, r),
		competitions: NewFetchCompetition(c, r),
		seasons:      NewFetchSeason(c, r),
		stages:       NewStageClient(c, r),
		groups:       NewFetchGroups(c, r),
		stadiums:     NewFetchStadiums(c, r),
		squads:       NewFetchSquads(c, r),
		matches:      NewFetchMatches(c, r, p),
	}
}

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
		if err := uc.fetchSeason(ctx, competitionID, stat.SeasonID); err != nil {
			return err
		}
	}

	return nil
}

func (uc Backfill) fetchSeason(ctx context.Context, competitionID, seasonID uint) error {
	if err := uc.seasons.Execute(ctx, seasonID); err != nil {
		return err
	}

	if err := uc.stages.Execute(ctx, seasonID); err != nil {
		return err
	}

	if err := uc.groups.Execute(ctx, seasonID); err != nil {
		return err
	}

	if err := uc.stadiums.Execute(ctx, seasonID); err != nil {
		return err
	}

	if err := uc.squads.Execute(ctx, competitionID, seasonID); err != nil {
		return err
	}

	if err := uc.matches.Execute(ctx, seasonID); err != nil {
		return err
	}

	return nil
}
