package season

import (
	"context"
	"database/sql"
	"testing"

	"almanaque/internal/database"
	"almanaque/internal/testdb"
	"almanaque/pkg/football"

	"github.com/jmoiron/sqlx"
)

type (
	scorerRow struct {
		PlayerID      uint `db:"player_id"`
		Goals         uint `db:"goals"`
		Assists       uint `db:"assists"`
		PenaltyGoals  uint `db:"penalty_goals"`
		MatchesPlayed uint `db:"matches_played"`
		Rank          uint `db:"rank"`
		Minutes       uint `db:"minutes_played"`
		TeamID        uint `db:"team_id"`
		Source        string
	}

	statsRow struct {
		AvgAttendance       uint    `db:"avg_attendance"`
		AvgTotalAttempts    float64 `db:"avg_total_attempts"`
		GoalsPerMatch       float64 `db:"goals_per_match"`
		GoalsScored         uint    `db:"goals_scored"`
		MatchesPlayed       uint    `db:"matches_played"`
		QualifiedTeams      uint    `db:"qualified_teams"`
		RedCardsPerMatch    float64 `db:"red_cards_per_match"`
		YellowCardsPerMatch float64 `db:"yellow_cards_per_match"`
		Source              string
	}
)

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestRecomputeSeasonStats_FillsWhatFIFAZeroed(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	ctx := context.Background()
	db := testdb.Open(t)
	repository := database.NewPostgres(db)
	testdb.SeedRecomputeSeason(t, db)

	// FIFA's running-season shape: zero stats, avg_total_attempts only.
	zero := football.SeasonStats{SeasonID: testdb.RecomputeSeasonID, AvgTotalAttempts: 12.5}
	if err := repository.SaveSeasonStats(ctx, zero); err != nil {
		t.Fatal(err)
	}

	uc := NewRecomputeSeasonStats(repository)
	if _, err := uc.Execute(ctx, testdb.RecomputeSeasonID, false); err != nil {
		t.Fatal(err)
	}

	assertDerivedStats(t, db)

	scorers := loadScorers(t, db)
	// Own goal and shootout kicks are not goals: scorers only.
	if len(scorers) != 2 {
		t.Fatalf("scorers = %+v, want players %d and %d only", scorers, testdb.ScorerOne, testdb.ScorerTwo)
	}

	one, two := scorers[testdb.ScorerOne], scorers[testdb.ScorerTwo]
	wantOne := scorerRow{PlayerID: testdb.ScorerOne, Goals: 2, Assists: 1, PenaltyGoals: 1, MatchesPlayed: 1, Rank: 1, TeamID: testdb.RecomputeHomeID, Source: "derived"}
	wantTwo := scorerRow{PlayerID: testdb.ScorerTwo, Goals: 1, MatchesPlayed: 1, Rank: 2, TeamID: testdb.RecomputeAwayID, Source: "derived"}

	if one != wantOne || two != wantTwo {
		t.Errorf("scorers = %+v, %+v, want %+v, %+v (a substitute who came on is an appearance)", one, two, wantOne, wantTwo)
	}

	// Idempotent.
	if _, err := uc.Execute(ctx, testdb.RecomputeSeasonID, false); err != nil {
		t.Fatal(err)
	}

	assertDerivedStats(t, db)

	if again := loadScorers(t, db); again[testdb.ScorerOne] != one || again[testdb.ScorerTwo] != two {
		t.Errorf("second run changed scorers: %+v", again)
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestRecomputeSeasonStats_SurvivesReingestion(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	ctx := context.Background()
	db := testdb.Open(t)
	repository := database.NewPostgres(db)
	testdb.SeedRecomputeSeason(t, db)

	zero := football.SeasonStats{SeasonID: testdb.RecomputeSeasonID}
	if err := repository.SaveSeasonStats(ctx, zero); err != nil {
		t.Fatal(err)
	}

	if _, err := NewRecomputeSeasonStats(repository).Execute(ctx, testdb.RecomputeSeasonID, false); err != nil {
		t.Fatal(err)
	}

	derived := loadScorers(t, db)[testdb.ScorerOne]

	// FIFA's next sync sends zeros again: the derived rows stay.
	if err := repository.SaveSeasonStats(ctx, zero); err != nil {
		t.Fatal(err)
	}

	zeroScorer := football.TopScorer{PlayerRanking: football.PlayerRanking{
		SeasonID: testdb.RecomputeSeasonID, PlayerID: testdb.ScorerOne, TeamID: testdb.RecomputeHomeID,
	}}
	if err := repository.SaveTopScorers(ctx, []football.TopScorer{zeroScorer}); err != nil {
		t.Fatal(err)
	}

	assertDerivedStats(t, db)

	if kept := loadScorers(t, db)[testdb.ScorerOne]; kept != derived {
		t.Errorf("zeroed FIFA row overwrote derived scorer: %+v, want %+v", kept, derived)
	}

	// Real FIFA data takes the rows back.
	realStats := football.SeasonStats{SeasonID: testdb.RecomputeSeasonID, MatchesPlayed: 64, GoalsScored: 172}
	if err := repository.SaveSeasonStats(ctx, realStats); err != nil {
		t.Fatal(err)
	}

	if got := loadStats(t, db); got.MatchesPlayed != 64 || got.Source != "fifa" {
		t.Errorf("stats after real FIFA data = %+v, want 64 matches from fifa", got)
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestRecomputeSeasonStats_KeepsFIFADataUnlessForced(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	ctx := context.Background()
	db := testdb.Open(t)
	repository := database.NewPostgres(db)
	testdb.SeedRecomputeSeason(t, db)

	fifa := football.SeasonStats{SeasonID: testdb.RecomputeSeasonID, MatchesPlayed: 64, GoalsScored: 172, GoalsPerMatch: 2.6875}
	if err := repository.SaveSeasonStats(ctx, fifa); err != nil {
		t.Fatal(err)
	}

	// FIFA's scorer: real appearances and minutes, null penalties (0).
	fifaScorer := football.TopScorer{
		PlayerRanking: football.PlayerRanking{
			SeasonID: testdb.RecomputeSeasonID, PlayerID: testdb.ScorerOne, TeamID: testdb.RecomputeHomeID,
			Rank: 1, MatchesPlayed: 7, MinutesPlayed: 597,
		},
		Goals: 8, Assists: 2, Attempts: 30,
	}
	if err := repository.SaveTopScorers(ctx, []football.TopScorer{fifaScorer}); err != nil {
		t.Fatal(err)
	}

	uc := NewRecomputeSeasonStats(repository)
	if _, err := uc.Execute(ctx, testdb.RecomputeSeasonID, false); err != nil {
		t.Fatal(err)
	}

	if got := loadStats(t, db); got.MatchesPlayed != 64 || got.GoalsScored != 172 || got.Source != "fifa" {
		t.Errorf("stats = %+v, want FIFA's left intact", got)
	}

	scorer := loadScorers(t, db)[testdb.ScorerOne]
	if scorer.Goals != 8 || scorer.MatchesPlayed != 7 || scorer.Source != "fifa" || scorer.PenaltyGoals != 1 {
		t.Errorf("scorer = %+v, want FIFA's goals and matches kept and 1 penalty goal filled in", scorer)
	}

	// FIFA's next sync sends the null penalties again; the count survives.
	if err := repository.SaveTopScorers(ctx, []football.TopScorer{fifaScorer}); err != nil {
		t.Fatal(err)
	}

	if kept := loadScorers(t, db)[testdb.ScorerOne]; kept.PenaltyGoals != 1 {
		t.Errorf("penalty_goals after re-ingestion = %d, want 1", kept.PenaltyGoals)
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestRecomputeSeasonStats_ForceRecomputesEverything(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	ctx := context.Background()
	db := testdb.Open(t)
	repository := database.NewPostgres(db)
	testdb.SeedRecomputeSeason(t, db)

	fifa := football.SeasonStats{SeasonID: testdb.RecomputeSeasonID, MatchesPlayed: 64, GoalsScored: 172}
	if err := repository.SaveSeasonStats(ctx, fifa); err != nil {
		t.Fatal(err)
	}

	fifaScorer := football.TopScorer{
		PlayerRanking: football.PlayerRanking{
			SeasonID: testdb.RecomputeSeasonID, PlayerID: testdb.ScorerOne, TeamID: testdb.RecomputeHomeID,
			Rank: 1, MatchesPlayed: 7, MinutesPlayed: 597,
		},
		Goals: 8,
	}
	if err := repository.SaveTopScorers(ctx, []football.TopScorer{fifaScorer}); err != nil {
		t.Fatal(err)
	}

	uc := NewRecomputeSeasonStats(repository)
	// Forced: everything derivable is recomputed; minutes stay.
	if _, err := uc.Execute(ctx, testdb.RecomputeSeasonID, true); err != nil {
		t.Fatal(err)
	}

	if got := loadStats(t, db); got.MatchesPlayed != 2 || got.GoalsScored != 3 || got.Source != "derived" {
		t.Errorf("forced stats = %+v, want derived 2 matches / 3 goals", got)
	}

	forced := loadScorers(t, db)[testdb.ScorerOne]
	if forced.Goals != 2 || forced.MatchesPlayed != 1 || forced.Source != "derived" || forced.Minutes != 597 {
		t.Errorf("forced scorer = %+v, want derived goals/matches with FIFA's minutes kept", forced)
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestRecomputeSeasonStats_UnknownSeason(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	db := testdb.Open(t)
	uc := NewRecomputeSeasonStats(database.NewPostgres(db))

	if _, err := uc.Execute(context.Background(), 999, false); err == nil {
		t.Fatal("want an error for an unknown season")
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestRecomputeSeasonStats_DerivesChampionOfFinalLeagueStage(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	ctx := context.Background()
	db := testdb.Open(t)
	repository := database.NewPostgres(db)
	seedFinalLeagueSeason(t, db)

	uc := NewRecomputeSeasonStats(repository)

	results, err := uc.Execute(ctx, testdb.RecomputeSeasonID, false)
	if err != nil {
		t.Fatal(err)
	}

	if !results[0].ChampionWritten || loadChampion(t, db) != int64(testdb.RecomputeAwayID) {
		t.Fatalf("champion = %d (written %v), want the table leader %d", loadChampion(t, db), results[0].ChampionWritten, testdb.RecomputeAwayID)
	}

	// A champion FIFA names is never replaced.
	testdb.Exec(t, db, `UPDATE season SET champion_team_id = $1 WHERE season_id = $2`, testdb.RecomputeHomeID, testdb.RecomputeSeasonID)

	if _, err := uc.Execute(ctx, testdb.RecomputeSeasonID, true); err != nil {
		t.Fatal(err)
	}

	if got := loadChampion(t, db); got != int64(testdb.RecomputeHomeID) {
		t.Errorf("champion = %d, want FIFA's %d kept", got, testdb.RecomputeHomeID)
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestRecomputeSeasonStats_NoChampionWithoutFinalLeagueStage(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	ctx := context.Background()
	db := testdb.Open(t)
	seedFinalLeagueSeason(t, db)
	testdb.Exec(t, db, `UPDATE stage SET type = 'GroupStage'`)

	if _, err := NewRecomputeSeasonStats(database.NewPostgres(db)).Execute(ctx, testdb.RecomputeSeasonID, false); err != nil {
		t.Fatal(err)
	}

	if got := loadChampion(t, db); got != 0 {
		t.Errorf("champion = %d, want none for a group stage", got)
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestListSeasonRunnersUp_FinalLeagueStage(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	ctx := context.Background()
	db := testdb.Open(t)
	repository := database.NewPostgres(db)
	seedFinalLeagueSeason(t, db)

	got, err := repository.ListSeasonRunnersUp(ctx, 17)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 || got[testdb.RecomputeSeasonID] != testdb.RecomputeHomeID {
		t.Fatalf("runners-up = %v, want the second of the table (%d) for season %d", got, testdb.RecomputeHomeID, testdb.RecomputeSeasonID)
	}

	// An edition with a "Final" stage takes its runner-up from that match, not from the table.
	testdb.Exec(t, db, `INSERT INTO stage (stage_id, season_id, competition_id, name, type, "order")
		VALUES (285074, $1, 17, 'Final', 'Knockout', 3)`, testdb.RecomputeSeasonID)

	if got, err = repository.ListSeasonRunnersUp(ctx, 17); err != nil || len(got) != 0 {
		t.Errorf("runners-up = %v (err %v), want none for an edition with a Final", got, err)
	}

	// A league stage with an unplayed match has no final table yet.
	testdb.Exec(t, db, `DELETE FROM stage WHERE stage_id = 285074`)
	testdb.Exec(t, db, `UPDATE match SET match_status = 'ToBePlayed'`)

	if got, err = repository.ListSeasonRunnersUp(ctx, 17); err != nil || len(got) != 0 {
		t.Errorf("runners-up = %v (err %v), want none while the league stage is unfinished", got, err)
	}
}

func loadChampion(t *testing.T, db *sqlx.DB) int64 {
	t.Helper()

	var champion sql.NullInt64
	if err := db.Get(&champion, `SELECT champion_team_id FROM season WHERE season_id = $1`, testdb.RecomputeSeasonID); err != nil {
		t.Fatal(err)
	}

	return champion.Int64
}

// seedFinalLeagueSeason stores a season whose last stage is a league with one
// played match, the away team leading its table.
func seedFinalLeagueSeason(t *testing.T, db *sqlx.DB) {
	t.Helper()

	testdb.Exec(t, db, `INSERT INTO country (country_code, name) VALUES ('BRA', 'Brazil')`)
	testdb.Exec(t, db, `INSERT INTO confederation (confederation_code, name, country_code) VALUES ('CONMEBOL', 'CONMEBOL', 'BRA')`)
	testdb.Exec(t, db, `INSERT INTO stadium (stadium_id, name) VALUES (0, 'Test Stadium')`)
	testdb.Exec(t, db, `INSERT INTO competition (competition_id, name) VALUES (17, 'FIFA World Cup')`)
	testdb.Exec(t, db, `INSERT INTO season (season_id, competition_id, name) VALUES ($1, 17, 'Brazil 1950')`, testdb.RecomputeSeasonID)
	testdb.Exec(t, db, `INSERT INTO stage (stage_id, season_id, competition_id, name, type, "order")
		VALUES (285073, $1, 17, 'Final Round', 'League', 2)`, testdb.RecomputeSeasonID)

	for _, id := range []uint{testdb.RecomputeHomeID, testdb.RecomputeAwayID} {
		testdb.Exec(t, db, `INSERT INTO team (team_id, country_code, confederation_code, name) VALUES ($1, 'BRA', 'CONMEBOL', 'Team')`, id)
	}

	testdb.Exec(t, db, `INSERT INTO match (match_id, competition_id, season_id, stage_id, date, local_date, home_team_id,
		away_team_id, regular_score_home, regular_score_away, stadium_id, match_status)
		VALUES (1, 17, $1, 285073, '1950-07-16T16:00:00Z', '1950-07-16T16:00:00Z', $2, $3, 1, 2, 0, 'Played')`,
		testdb.RecomputeSeasonID, testdb.RecomputeHomeID, testdb.RecomputeAwayID)

	standing := `INSERT INTO standing (season_id, competition_id, stage_id, team_id, position) VALUES ($1, 17, 285073, $2, $3)`
	testdb.Exec(t, db, standing, testdb.RecomputeSeasonID, testdb.RecomputeHomeID, 2)
	testdb.Exec(t, db, standing, testdb.RecomputeSeasonID, testdb.RecomputeAwayID, 1)
}

func loadScorers(t *testing.T, db *sqlx.DB) map[uint]scorerRow {
	t.Helper()

	var rows []scorerRow
	if err := db.Select(&rows, `SELECT player_id, goals, assists, penalty_goals, matches_played, rank,
		minutes_played, team_id, source FROM season_top_scorer WHERE season_id = $1`, testdb.RecomputeSeasonID); err != nil {
		t.Fatal(err)
	}

	got := make(map[uint]scorerRow, len(rows))
	for _, r := range rows {
		got[r.PlayerID] = r
	}

	return got
}

func loadStats(t *testing.T, db *sqlx.DB) statsRow {
	t.Helper()

	var row statsRow
	if err := db.Get(&row, `SELECT avg_attendance, avg_total_attempts, goals_per_match, goals_scored, matches_played,
		qualified_teams, red_cards_per_match, yellow_cards_per_match, source FROM season_stats WHERE season_id = $1`,
		testdb.RecomputeSeasonID); err != nil {
		t.Fatal(err)
	}

	return row
}

// assertDerivedStats checks the numbers the seeded season derives to: two
// played matches, 3 goals (own goal and extra time included, shootout kicks
// not), a double yellow counted as a yellow and not as a red, and the
// non-derivable avg_total_attempts left as FIFA stored it.
func assertDerivedStats(t *testing.T, db *sqlx.DB) {
	t.Helper()

	got := loadStats(t, db)
	want := statsRow{
		AvgAttendance: 50000, AvgTotalAttempts: got.AvgTotalAttempts, GoalsPerMatch: 1.5, GoalsScored: 3,
		MatchesPlayed: 2, QualifiedTeams: 2, RedCardsPerMatch: 0.5, YellowCardsPerMatch: 1, Source: "derived",
	}

	if got != want {
		t.Errorf("stats = %+v, want %+v", got, want)
	}
}
