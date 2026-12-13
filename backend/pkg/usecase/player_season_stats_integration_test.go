package usecase

import (
	"context"
	"testing"

	"fifa-dataset/internal/database"
	"fifa-dataset/pkg/football"
)

const (
	playerStatsSeasonID uint = 255711
)

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestPlayerSeasonStats_RankingByDistance(t *testing.T) {
	repository, ctx := seedPlayerSeasonStats(t)

	const seasonID = playerStatsSeasonID

	// ranking by distance is in kilometers, highest first, positive values only.
	metric, _ := football.ParseStatMetric("distance")

	entries, err := repository.ListSeasonPlayerStatRanking(ctx, seasonID, metric)
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 2 || entries[0].Player.PlayerID != 11 || entries[1].Player.PlayerID != 10 {
		t.Fatalf("entries = %+v, want players 11, 10", entries)
	}

	if entries[0].Value != 80.1 || entries[0].MinutesPlayed != 690 || entries[0].MatchesPlayed != 7 || entries[0].Team.TeamID != 1 {
		t.Errorf("first entry = %+v, want 80.1 km, 690 min, 7 matches, team 1", entries[0])
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestPlayerSeasonStats_RankingFindsEitherSpelling(t *testing.T) {
	repository, ctx := seedPlayerSeasonStats(t)

	const seasonID = playerStatsSeasonID

	// a metric FIFA spells two ways is found under either.
	metric, _ := football.ParseStatMetric("saves")

	entries, err := repository.ListSeasonPlayerStatRanking(ctx, seasonID, metric)
	if err != nil || len(entries) != 1 || entries[0].Player.PlayerID != 12 || entries[0].Value != 21 {
		t.Errorf("entries = %+v, err = %v, want the goalkeeper with 21", entries, err)
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestPlayerSeasonStats_RankingWithoutTheMetricIsEmpty(t *testing.T) {
	repository, ctx := seedPlayerSeasonStats(t)

	const seasonID = playerStatsSeasonID

	// an edition without the metric ranks nobody.
	metric, _ := football.ParseStatMetric("xg")

	entries, err := repository.ListSeasonPlayerStatRanking(ctx, seasonID, metric)
	if err != nil || len(entries) != 0 {
		t.Errorf("entries = %+v, err = %v, want none", entries, err)
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestPlayerSeasonStats_PlayerStatistics(t *testing.T) {
	repository, ctx := seedPlayerSeasonStats(t)

	const seasonID = playerStatsSeasonID

	// a player's statistics carry the team, minutes and the scoring table's goals.
	seasons, err := repository.ListPlayerSeasonStatistics(ctx, 10)
	if err != nil || len(seasons) != 1 {
		t.Fatalf("seasons = %+v, err = %v, want 1", seasons, err)
	}

	season := seasons[0]
	if season.SeasonID != seasonID || season.Year != 2022 || season.CompetitionID != 17 || season.Team.TeamID != 2 {
		t.Errorf("season = %+v", season)
	}

	if season.MinutesPlayed != 690 || season.MatchesPlayed != 7 {
		t.Errorf("minutes = %v, matches = %d, want 690 and 7", season.MinutesPlayed, season.MatchesPlayed)
	}

	values := map[string]float64{}
	for _, s := range season.Statistics {
		values[s.Name] = s.Value
	}

	if values[football.StatGoals] != 8 || values[football.StatAssists] != 2 {
		t.Errorf("goals = %v, assists = %v, want the scoring table's 8 and 2", values[football.StatGoals], values[football.StatAssists])
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestPlayerSeasonStats_PlayerWithoutStatistics(t *testing.T) {
	repository, ctx := seedPlayerSeasonStats(t)

	// a player without statistics gets an empty list.
	seasons, err := repository.ListPlayerSeasonStatistics(ctx, 404)
	if err != nil || seasons == nil || len(seasons) != 0 {
		t.Errorf("seasons = %#v, err = %v, want an empty non-nil list", seasons, err)
	}
}

// seedPlayerSeasonStats fills the test database with four squad players and a
// season's statistics, saved twice to prove the upsert is idempotent. It skips
// the test in short mode.
func seedPlayerSeasonStats(t *testing.T) (*database.Postgres, context.Context) {
	t.Helper()

	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	const seasonID = playerStatsSeasonID

	db := newBackfillDB(t)
	repository := database.NewPostgres(db)
	ctx := context.Background()

	seedWorldCup(t, repository)

	if err := repository.SavePlayers(ctx, []football.Player{
		{PlayerID: 10, Name: "Kylian MBAPPE", ShortName: "Mbappe"},
		{PlayerID: 11, Name: "Lionel MESSI", ShortName: "Messi"},
		{PlayerID: 12, Name: "Emiliano MARTINEZ", ShortName: "Martinez"},
		{PlayerID: 13, Name: "Bench WARMER", ShortName: "Warmer"},
	}); err != nil {
		t.Fatal(err)
	}

	mustExec(t, db, `INSERT INTO squad_player (team_id, player_id, season_id) VALUES (2, 10, $1), (1, 11, $1), (1, 12, $1), (1, 13, $1)`, seasonID)

	statistics := football.SeasonStatistics{
		SeasonID: seasonID,
		Players: []football.PlayerStatistics{
			{PlayerID: 10, Statistics: []football.Statistic{
				{Name: football.StatGoals, Value: 7}, {Name: football.StatTimePlayed, Value: 690}, {Name: football.StatMatchesPlayed, Value: 7},
				{Name: football.StatTotalDistance, Value: 74300}, {Name: football.StatTopSpeed, Value: 35.3},
			}},
			{PlayerID: 11, Statistics: []football.Statistic{
				{Name: football.StatTimePlayed, Value: 690}, {Name: football.StatMatchesPlayed, Value: 7},
				{Name: football.StatTotalDistance, Value: 80100}, {Name: football.StatTopSpeed, Value: 31.2},
			}},
			// The goalkeeper's saves are sent under the short spelling in 2026.
			{PlayerID: 12, Statistics: []football.Statistic{
				{Name: football.StatGoalkeeperSavesShort, Value: 21}, {Name: football.StatTimePlayed, Value: 780}, {Name: football.StatMatchesPlayed, Value: 7},
			}},
			// No distance recorded: left out of the ranking.
			{PlayerID: 13, Statistics: []football.Statistic{{Name: football.StatTotalDistance, Value: 0}, {Name: football.StatTimePlayed, Value: 0}}},
			// Not a player of this database: left out too.
			{PlayerID: 999, Statistics: []football.Statistic{{Name: football.StatTotalDistance, Value: 99999}}},
		},
	}

	for range 2 {
		if err := repository.SaveSeasonStatistics(ctx, statistics); err != nil {
			t.Fatal(err)
		}
	}

	// FIFA says 7 goals, the scoring table says 8 (a goal counted after the
	// payload): the profile must agree with the scoring table.
	if err := repository.SaveTopScorers(ctx, []football.TopScorer{{
		PlayerRanking: football.PlayerRanking{SeasonID: seasonID, PlayerID: 10, TeamID: 2, Rank: 1, MatchesPlayed: 7, MinutesPlayed: 690},
		Goals:         8, Assists: 2,
	}}); err != nil {
		t.Fatal(err)
	}

	return repository, ctx
}
