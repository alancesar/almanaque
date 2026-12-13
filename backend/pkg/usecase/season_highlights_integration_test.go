package usecase

import (
	"testing"

	"fifa-dataset/internal/database"
	"fifa-dataset/pkg/football"
)

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestSeasonHighlights_TeamRanking(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	db := newBackfillDB(t)
	repository := database.NewPostgres(db)
	ctx := t.Context()

	seedWorldCup(t, repository)

	err := repository.SaveSeasonStatistics(ctx, football.SeasonStatistics{
		SeasonID: playerStatsSeasonID,
		Teams: []football.TeamStatistics{
			{TeamID: 1, Statistics: []football.Statistic{
				{Name: football.StatMatchesPlayed, Value: 7}, {Name: football.StatPossession, Value: 55}, {Name: football.StatGoalsConceded, Value: 3},
			}},
			{TeamID: 2, Statistics: []football.Statistic{
				{Name: football.StatMatchesPlayed, Value: 4}, {Name: football.StatPossession, Value: 62}, {Name: football.StatGoalsConceded, Value: 0},
			}},
			// The -1 entry is not a team: it must not rank.
			{TeamID: 0, Statistics: []football.Statistic{{Name: football.StatPossession, Value: 90}}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	uc := NewListSeasonTeamRanking(repository)

	possession, err := uc.Execute(ctx, playerStatsSeasonID, "possession")
	if err != nil || len(possession.Entries) != 2 || possession.Entries[0].Team.TeamID != 2 || possession.Entries[0].Value != 62 {
		t.Fatalf("possession = %+v, err = %v, want team 2 first with 62", possession, err)
	}

	defence, err := uc.Execute(ctx, playerStatsSeasonID, "goals-conceded")
	if err != nil || len(defence.Entries) != 2 || defence.Entries[0].Team.TeamID != 2 || defence.Entries[0].Value != 0 {
		t.Fatalf("defence = %+v, err = %v, want the clean-sheet team first with 0", defence, err)
	}

	// An edition without the metric ranks nobody.
	xg, err := uc.Execute(ctx, playerStatsSeasonID, "xg")
	if err != nil || len(xg.Entries) != 0 {
		t.Fatalf("xg = %+v, err = %v, want none", xg, err)
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestSeasonHighlights_PowerRanking(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	db := newBackfillDB(t)
	repository := database.NewPostgres(db)
	ctx := t.Context()

	seedWorldCup(t, repository)

	if err := repository.SavePlayers(ctx, []football.Player{
		{PlayerID: 10, Name: "Kylian MBAPPE", ShortName: "Mbappe"},
		{PlayerID: 11, Name: "Lionel MESSI", ShortName: "Messi"},
	}); err != nil {
		t.Fatal(err)
	}

	change := 3

	err := repository.SaveSeasonStatistics(ctx, football.SeasonStatistics{
		SeasonID: playerStatsSeasonID,
		PowerRanking: football.PowerRanking{Entries: []football.PowerRankingEntry{
			{PlayerID: 11, TeamID: 1, Category: football.PowerRankingAttacking, Score: 8.1, Rank: 2},
			{PlayerID: 10, TeamID: 2, Category: football.PowerRankingAttacking, Score: 9.4, Rank: 1, RankChange: &change},
			{PlayerID: 11, TeamID: 1, Category: football.PowerRankingDefensive, Score: 5, Rank: 1},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	uc := NewListSeasonPowerRanking(repository)

	got, err := uc.Execute(ctx, playerStatsSeasonID, football.PowerRankingAttacking)
	if err != nil || len(got.Entries) != 2 {
		t.Fatalf("attacking = %+v, err = %v, want 2 entries", got, err)
	}

	if first := got.Entries[0]; first.Player.PlayerID != 10 || first.Team.TeamID != 2 || first.Rank != 1 || first.RankChange == nil || *first.RankChange != 3 {
		t.Errorf("first = %+v, want Mbappe, team 2, rank 1, change +3", first)
	}

	if got.Entries[1].RankChange != nil {
		t.Errorf("second rank change = %v, want nil", *got.Entries[1].RankChange)
	}

	// An edition without a power ranking answers an empty list.
	empty, err := uc.Execute(ctx, 289120, football.PowerRankingAttacking)
	if err != nil || empty.Entries == nil || len(empty.Entries) != 0 {
		t.Errorf("empty = %+v, err = %v, want an empty non-nil list", empty, err)
	}
}
