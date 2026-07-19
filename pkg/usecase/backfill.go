package usecase

import (
	"context"
	"fifa-dataset/pkg/football"
	"fmt"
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

	Backfill struct {
		statsClient  StatsClient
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

func NewBackfill(c BackfillClient, r BackfillRepository, p MatchEventPublisher) *Backfill {
	return &Backfill{
		statsClient:  c,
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
	fmt.Println("fetching system data")
	if err := uc.system.Execute(ctx); err != nil {
		return err
	}

	fmt.Println("fetching competition data")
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

		fmt.Println("fetching", stat.Name, "data")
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
