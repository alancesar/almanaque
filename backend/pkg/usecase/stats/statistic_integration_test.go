package stats

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"testing"
	"time"

	"almanaque/internal/testdb"

	"almanaque/internal/database"
	"almanaque/pkg/apperr"
	"almanaque/pkg/football"

	"github.com/jmoiron/sqlx"
)

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestStatistics_RoundTrip(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	const (
		seasonID uint = 255711
		stageID  uint = 285063
	)

	db := testdb.Open(t)
	repository := database.NewPostgres(db)
	ctx := context.Background()

	testdb.SeedWorldCup(t, repository)
	testdb.Exec(t, db, `INSERT INTO stage (stage_id, season_id, competition_id, name, start_date, end_date, type, "order", created_at, updated_at)
		VALUES ($1, $2, 17, 'First Stage', '2022-11-20', '2022-12-02', 'GroupStage', 1, now(), now())`, stageID, seasonID)
	testdb.Exec(t, db, `INSERT INTO city (city_id, name, country_code, created_at, updated_at) VALUES (7, 'Lusail', 'QAT', now(), now())`)
	testdb.Exec(t, db, `INSERT INTO stadium (stadium_id, name, city_id, created_at, updated_at) VALUES (0, 'Test Stadium', 7, now(), now())`)

	kickoff := time.Date(2022, 11, 20, 15, 0, 0, 0, time.UTC)
	for _, match := range []football.Match{
		statisticsTestMatch(1, 128083, football.MatchStatusPlayed, kickoff),
		statisticsTestMatch(2, 0, football.MatchStatusPlayed, kickoff.Add(time.Hour)),
		statisticsTestMatch(3, 128085, football.MatchStatusToBePlayed, kickoff.Add(2*time.Hour)),
	} {
		if err := repository.SaveMatch(ctx, match); err != nil {
			t.Fatal(err)
		}
	}

	// The IdIFES survives the round trip; a match with none reads back as 0.
	if got, err := repository.GetMatchByID(ctx, 1); err != nil || got.IFESID != 128083 {
		t.Fatalf("match 1 = %+v, %v, want IFESID 128083", got, err)
	}

	if got, err := repository.GetMatchByID(ctx, 2); err != nil || got.IFESID != 0 {
		t.Fatalf("match 2 = %+v, %v, want IFESID 0", got, err)
	}

	// Only a played match with an IdIFES is waiting for statistics, of each resource.
	assertMissingStatistics(t, seasonID, repository.ListMatchesMissingTeamStatistics, 1)
	assertMissingStatistics(t, seasonID, repository.ListMatchesMissingPlayerStatistics, 1)
	assertMissingStatistics(t, seasonID, repository.ListMatchesMissingPowerRanking, 1)

	statistics := football.MatchStatistics{
		MatchID: 1,
		Teams: []football.TeamStatistics{
			{TeamID: 0, Statistics: []football.Statistic{{Name: "Possession", Value: 12.9}}},
			{TeamID: 43922, Statistics: []football.Statistic{{Name: "Goals", Value: 3}, {Name: "BrandNewMetric", Value: 1.5}}},
		},
		Players: []football.PlayerStatistics{
			{PlayerID: 229397, Statistics: []football.Statistic{{Name: "Goals", Value: 2}}},
		},
		PowerRanking: football.PowerRanking{Entries: []football.PowerRankingEntry{
			{PlayerID: 229397, TeamID: 43922, Category: football.PowerRankingAttacking, Score: 5.2, Rank: 4, RankWithinTeam: new(uint(1))},
			{PlayerID: 308300, TeamID: 43922, Category: football.PowerRankingInPossession, Score: 6.5, Rank: 1, RankChange: new(-2)},
		}},
	}

	// The three resources are stored apart: with the teams saved, the players and
	// the ranking of the match are still missing.
	if err := repository.SaveMatchTeamStatistics(ctx, statistics.MatchID, statistics.Teams); err != nil {
		t.Fatal(err)
	}

	assertMissingStatistics(t, seasonID, repository.ListMatchesMissingTeamStatistics)
	assertMissingStatistics(t, seasonID, repository.ListMatchesMissingPlayerStatistics, 1)
	assertMissingStatistics(t, seasonID, repository.ListMatchesMissingPowerRanking, 1)

	for range 2 {
		saveMatchStatistics(t, repository, statistics)
	}

	// Saving twice is idempotent: team 0 and team 43922 keep one row per metric.
	testdb.AssertCount(t, db, "match_team_stat", 3)
	testdb.AssertCount(t, db, "match_player_stat", 1)
	testdb.AssertCount(t, db, "match_power_ranking", 2)
	assertMissingStatistics(t, seasonID, repository.ListMatchesMissingTeamStatistics)
	assertMissingStatistics(t, seasonID, repository.ListMatchesMissingPlayerStatistics)
	assertMissingStatistics(t, seasonID, repository.ListMatchesMissingPowerRanking)

	statistics.Teams[1].Statistics[0].Value = 4
	saveMatchStatistics(t, repository, statistics)

	// A second save with a new value updates the row instead of adding one.
	var value float64
	if err := db.Get(&value, `SELECT value FROM match_team_stat WHERE match_id = 1 AND team_id = 43922 AND name = 'Goals'`); err != nil {
		t.Fatal(err)
	}

	if value != 4 {
		t.Errorf("Goals = %v, want the updated 4", value)
	}

	testdb.AssertCount(t, db, "match_team_stat", 3)

	assertRankingNulls(t, db)
	assertMatchStatisticsRead(t, repository)

	season := football.SeasonStatistics{
		SeasonID: seasonID,
		Teams:    []football.TeamStatistics{{TeamID: 43922, Statistics: []football.Statistic{{Name: "Goals", Value: 15}}}},
		Players:  []football.PlayerStatistics{{PlayerID: 229397, Statistics: []football.Statistic{{Name: "Goals", Value: 7}}}},
	}

	for range 2 {
		if err := repository.SaveSeasonStatistics(ctx, season); err != nil {
			t.Fatal(err)
		}
	}

	testdb.AssertCount(t, db, "season_team_stat", 1)
	testdb.AssertCount(t, db, "season_player_stat", 1)
	testdb.AssertCount(t, db, "season_power_ranking", 0)
}

func statisticsTestMatch(matchID, ifesID uint, status football.MatchStatus, kickoff time.Time) football.Match {
	return football.Match{
		MatchKey:    football.MatchKey{MatchID: matchID, CompetitionID: 17, SeasonID: 255711, StageID: 285063},
		Date:        kickoff,
		LocalDate:   kickoff,
		HomeTeam:    football.MatchTeam{TeamID: 1},
		AwayTeam:    football.MatchTeam{TeamID: 2},
		MatchStatus: status,
		MatchNumber: matchID,
		IFESID:      ifesID,
	}
}

// saveMatchStatistics stores the three resources of a match, each apart.
func saveMatchStatistics(t *testing.T, repository *database.Postgres, s football.MatchStatistics) {
	t.Helper()

	ctx := context.Background()

	if err := repository.SaveMatchTeamStatistics(ctx, s.MatchID, s.Teams); err != nil {
		t.Fatal(err)
	}

	if err := repository.SaveMatchPlayerStatistics(ctx, s.MatchID, s.Players); err != nil {
		t.Fatal(err)
	}

	if err := repository.SaveMatchPowerRanking(ctx, s.MatchID, s.PowerRanking); err != nil {
		t.Fatal(err)
	}
}

func assertMissingStatistics(t *testing.T, seasonID uint, list func(context.Context, uint) ([]football.Match, error), want ...uint) {
	t.Helper()

	got, err := list(context.Background(), seasonID)
	if err != nil {
		t.Fatal(err)
	}

	ids := make([]uint, len(got))
	for i, match := range got {
		ids[i] = match.MatchID
	}

	if !slices.Equal(ids, want) {
		t.Fatalf("matches missing statistics = %v, want %v", ids, want)
	}
}

// assertRankingNulls checks that a rank change FIFA did not send and the
// within-team rank of a goalkeeper are stored as NULL, not 0.
func assertRankingNulls(t *testing.T, db *sqlx.DB) {
	t.Helper()

	var change, within []sql.NullInt64
	if err := db.Select(&change, `SELECT rank_change FROM match_power_ranking ORDER BY player_id`); err != nil {
		t.Fatal(err)
	}

	if err := db.Select(&within, `SELECT rank_within_team FROM match_power_ranking ORDER BY player_id`); err != nil {
		t.Fatal(err)
	}

	// Messi: no change reported, 1st in team. The goalkeeper: -2, not ranked in team.
	if change[0].Valid || change[1].Int64 != -2 || within[0].Int64 != 1 || within[1].Valid {
		t.Errorf("rank_change = %v, rank_within_team = %v, want [NULL -2] and [1 NULL]", change, within)
	}
}

func assertMatchStatisticsRead(t *testing.T, repository *database.Postgres) {
	t.Helper()

	got, err := repository.GetMatchStatistics(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}

	if len(got.Teams) != 2 || got.Teams[0].TeamID != 0 || len(got.Teams[1].Statistics) != 2 {
		t.Errorf("teams = %+v, want team 0 then team 43922 with 2 metrics", got.Teams)
	}

	if len(got.Players) != 1 || got.Players[0].PlayerID != 229397 {
		t.Errorf("players = %+v, want player 229397 only", got.Players)
	}

	if len(got.PowerRanking.Entries) != 2 {
		t.Fatalf("power ranking = %+v, want 2 entries", got.PowerRanking.Entries)
	}

	// Ordered by category: attacking before in_possession.
	attacking, possession := got.PowerRanking.Entries[0], got.PowerRanking.Entries[1]
	if attacking.PlayerID != 229397 || attacking.RankChange != nil || attacking.RankWithinTeam == nil || *attacking.RankWithinTeam != 1 {
		t.Errorf("attacking = %+v, want player 229397 with rank within team 1 and no rank change", attacking)
	}

	if possession.RankChange == nil || *possession.RankChange != -2 || possession.RankWithinTeam != nil {
		t.Errorf("in_possession = %+v, want rank change -2 and no rank within team", possession)
	}

	assertMatchStatisticsEmpty(t, repository)
}

func assertMatchStatisticsEmpty(t *testing.T, repository *database.Postgres) {
	t.Helper()

	// A played match with nothing stored reads back empty; an unknown one is not found.
	empty, err := repository.GetMatchStatistics(context.Background(), 2)
	if err != nil || len(empty.Teams) != 0 || len(empty.Players) != 0 || len(empty.PowerRanking.Entries) != 0 {
		t.Errorf("match 2 = %+v, %v, want empty lists", empty, err)
	}

	if _, err := repository.GetMatchStatistics(context.Background(), 999); !errors.Is(err, apperr.ErrRecordNotFound) {
		t.Errorf("unknown match err = %v, want ErrRecordNotFound", err)
	}
}
