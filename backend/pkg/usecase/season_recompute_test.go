package usecase

import (
	"context"
	"database/sql"
	"testing"

	"almanaque/internal/database"
	"almanaque/pkg/football"

	"github.com/jmoiron/sqlx"
)

const (
	recomputeSeasonID uint = 255711
	recomputeHomeID   uint = 43922
	recomputeAwayID   uint = 43976
	scorerOne         uint = 1 // two goals (one penalty), one assist, starter
	scorerTwo         uint = 2 // one goal in extra time, came on as a substitute
	ownGoalPlayer     uint = 3 // own goal only
	shootoutPlayer    uint = 4 // shootout kicks only
	benchPlayer       uint = 5 // unused substitute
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
	db := newBackfillDB(t)
	repository := database.NewPostgres(db)
	seedRecomputeSeason(t, db)

	// FIFA's running-season shape: zero stats, avg_total_attempts only.
	zero := football.SeasonStats{SeasonID: recomputeSeasonID, AvgTotalAttempts: 12.5}
	if err := repository.SaveSeasonStats(ctx, zero); err != nil {
		t.Fatal(err)
	}

	uc := NewRecomputeSeasonStats(repository)
	if _, err := uc.Execute(ctx, recomputeSeasonID, false); err != nil {
		t.Fatal(err)
	}

	assertDerivedStats(t, db)

	scorers := loadScorers(t, db)
	// Own goal and shootout kicks are not goals: scorers only.
	if len(scorers) != 2 {
		t.Fatalf("scorers = %+v, want players %d and %d only", scorers, scorerOne, scorerTwo)
	}

	one, two := scorers[scorerOne], scorers[scorerTwo]
	wantOne := scorerRow{PlayerID: scorerOne, Goals: 2, Assists: 1, PenaltyGoals: 1, MatchesPlayed: 1, Rank: 1, TeamID: recomputeHomeID, Source: "derived"}
	wantTwo := scorerRow{PlayerID: scorerTwo, Goals: 1, MatchesPlayed: 1, Rank: 2, TeamID: recomputeAwayID, Source: "derived"}

	if one != wantOne || two != wantTwo {
		t.Errorf("scorers = %+v, %+v, want %+v, %+v (a substitute who came on is an appearance)", one, two, wantOne, wantTwo)
	}

	// Idempotent.
	if _, err := uc.Execute(ctx, recomputeSeasonID, false); err != nil {
		t.Fatal(err)
	}

	assertDerivedStats(t, db)

	if again := loadScorers(t, db); again[scorerOne] != one || again[scorerTwo] != two {
		t.Errorf("second run changed scorers: %+v", again)
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestRecomputeSeasonStats_SurvivesReingestion(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	ctx := context.Background()
	db := newBackfillDB(t)
	repository := database.NewPostgres(db)
	seedRecomputeSeason(t, db)

	zero := football.SeasonStats{SeasonID: recomputeSeasonID}
	if err := repository.SaveSeasonStats(ctx, zero); err != nil {
		t.Fatal(err)
	}

	if _, err := NewRecomputeSeasonStats(repository).Execute(ctx, recomputeSeasonID, false); err != nil {
		t.Fatal(err)
	}

	derived := loadScorers(t, db)[scorerOne]

	// FIFA's next sync sends zeros again: the derived rows stay.
	if err := repository.SaveSeasonStats(ctx, zero); err != nil {
		t.Fatal(err)
	}

	zeroScorer := football.TopScorer{PlayerRanking: football.PlayerRanking{
		SeasonID: recomputeSeasonID, PlayerID: scorerOne, TeamID: recomputeHomeID,
	}}
	if err := repository.SaveTopScorers(ctx, []football.TopScorer{zeroScorer}); err != nil {
		t.Fatal(err)
	}

	assertDerivedStats(t, db)

	if kept := loadScorers(t, db)[scorerOne]; kept != derived {
		t.Errorf("zeroed FIFA row overwrote derived scorer: %+v, want %+v", kept, derived)
	}

	// Real FIFA data takes the rows back.
	realStats := football.SeasonStats{SeasonID: recomputeSeasonID, MatchesPlayed: 64, GoalsScored: 172}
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
	db := newBackfillDB(t)
	repository := database.NewPostgres(db)
	seedRecomputeSeason(t, db)

	fifa := football.SeasonStats{SeasonID: recomputeSeasonID, MatchesPlayed: 64, GoalsScored: 172, GoalsPerMatch: 2.6875}
	if err := repository.SaveSeasonStats(ctx, fifa); err != nil {
		t.Fatal(err)
	}

	// FIFA's scorer: real appearances and minutes, null penalties (0).
	fifaScorer := football.TopScorer{
		PlayerRanking: football.PlayerRanking{
			SeasonID: recomputeSeasonID, PlayerID: scorerOne, TeamID: recomputeHomeID,
			Rank: 1, MatchesPlayed: 7, MinutesPlayed: 597,
		},
		Goals: 8, Assists: 2, Attempts: 30,
	}
	if err := repository.SaveTopScorers(ctx, []football.TopScorer{fifaScorer}); err != nil {
		t.Fatal(err)
	}

	uc := NewRecomputeSeasonStats(repository)
	if _, err := uc.Execute(ctx, recomputeSeasonID, false); err != nil {
		t.Fatal(err)
	}

	if got := loadStats(t, db); got.MatchesPlayed != 64 || got.GoalsScored != 172 || got.Source != "fifa" {
		t.Errorf("stats = %+v, want FIFA's left intact", got)
	}

	scorer := loadScorers(t, db)[scorerOne]
	if scorer.Goals != 8 || scorer.MatchesPlayed != 7 || scorer.Source != "fifa" || scorer.PenaltyGoals != 1 {
		t.Errorf("scorer = %+v, want FIFA's goals and matches kept and 1 penalty goal filled in", scorer)
	}

	// FIFA's next sync sends the null penalties again; the count survives.
	if err := repository.SaveTopScorers(ctx, []football.TopScorer{fifaScorer}); err != nil {
		t.Fatal(err)
	}

	if kept := loadScorers(t, db)[scorerOne]; kept.PenaltyGoals != 1 {
		t.Errorf("penalty_goals after re-ingestion = %d, want 1", kept.PenaltyGoals)
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestRecomputeSeasonStats_ForceRecomputesEverything(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	ctx := context.Background()
	db := newBackfillDB(t)
	repository := database.NewPostgres(db)
	seedRecomputeSeason(t, db)

	fifa := football.SeasonStats{SeasonID: recomputeSeasonID, MatchesPlayed: 64, GoalsScored: 172}
	if err := repository.SaveSeasonStats(ctx, fifa); err != nil {
		t.Fatal(err)
	}

	fifaScorer := football.TopScorer{
		PlayerRanking: football.PlayerRanking{
			SeasonID: recomputeSeasonID, PlayerID: scorerOne, TeamID: recomputeHomeID,
			Rank: 1, MatchesPlayed: 7, MinutesPlayed: 597,
		},
		Goals: 8,
	}
	if err := repository.SaveTopScorers(ctx, []football.TopScorer{fifaScorer}); err != nil {
		t.Fatal(err)
	}

	uc := NewRecomputeSeasonStats(repository)
	// Forced: everything derivable is recomputed; minutes stay.
	if _, err := uc.Execute(ctx, recomputeSeasonID, true); err != nil {
		t.Fatal(err)
	}

	if got := loadStats(t, db); got.MatchesPlayed != 2 || got.GoalsScored != 3 || got.Source != "derived" {
		t.Errorf("forced stats = %+v, want derived 2 matches / 3 goals", got)
	}

	forced := loadScorers(t, db)[scorerOne]
	if forced.Goals != 2 || forced.MatchesPlayed != 1 || forced.Source != "derived" || forced.Minutes != 597 {
		t.Errorf("forced scorer = %+v, want derived goals/matches with FIFA's minutes kept", forced)
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestRecomputeSeasonStats_UnknownSeason(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	db := newBackfillDB(t)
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
	db := newBackfillDB(t)
	repository := database.NewPostgres(db)
	seedFinalLeagueSeason(t, db)

	uc := NewRecomputeSeasonStats(repository)

	results, err := uc.Execute(ctx, recomputeSeasonID, false)
	if err != nil {
		t.Fatal(err)
	}

	if !results[0].ChampionWritten || loadChampion(t, db) != int64(recomputeAwayID) {
		t.Fatalf("champion = %d (written %v), want the table leader %d", loadChampion(t, db), results[0].ChampionWritten, recomputeAwayID)
	}

	// A champion FIFA names is never replaced.
	mustExec(t, db, `UPDATE season SET champion_team_id = $1 WHERE season_id = $2`, recomputeHomeID, recomputeSeasonID)

	if _, err := uc.Execute(ctx, recomputeSeasonID, true); err != nil {
		t.Fatal(err)
	}

	if got := loadChampion(t, db); got != int64(recomputeHomeID) {
		t.Errorf("champion = %d, want FIFA's %d kept", got, recomputeHomeID)
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestRecomputeSeasonStats_NoChampionWithoutFinalLeagueStage(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	ctx := context.Background()
	db := newBackfillDB(t)
	seedFinalLeagueSeason(t, db)
	mustExec(t, db, `UPDATE stage SET type = 'GroupStage'`)

	if _, err := NewRecomputeSeasonStats(database.NewPostgres(db)).Execute(ctx, recomputeSeasonID, false); err != nil {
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
	db := newBackfillDB(t)
	repository := database.NewPostgres(db)
	seedFinalLeagueSeason(t, db)

	got, err := repository.ListSeasonRunnersUp(ctx, 17)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 || got[recomputeSeasonID] != recomputeHomeID {
		t.Fatalf("runners-up = %v, want the second of the table (%d) for season %d", got, recomputeHomeID, recomputeSeasonID)
	}

	// An edition with a "Final" stage takes its runner-up from that match, not from the table.
	mustExec(t, db, `INSERT INTO stage (stage_id, season_id, competition_id, name, type, "order")
		VALUES (285074, $1, 17, 'Final', 'Knockout', 3)`, recomputeSeasonID)

	if got, err = repository.ListSeasonRunnersUp(ctx, 17); err != nil || len(got) != 0 {
		t.Errorf("runners-up = %v (err %v), want none for an edition with a Final", got, err)
	}

	// A league stage with an unplayed match has no final table yet.
	mustExec(t, db, `DELETE FROM stage WHERE stage_id = 285074`)
	mustExec(t, db, `UPDATE match SET match_status = 'ToBePlayed'`)

	if got, err = repository.ListSeasonRunnersUp(ctx, 17); err != nil || len(got) != 0 {
		t.Errorf("runners-up = %v (err %v), want none while the league stage is unfinished", got, err)
	}
}

func loadChampion(t *testing.T, db *sqlx.DB) int64 {
	t.Helper()

	var champion sql.NullInt64
	if err := db.Get(&champion, `SELECT champion_team_id FROM season WHERE season_id = $1`, recomputeSeasonID); err != nil {
		t.Fatal(err)
	}

	return champion.Int64
}

// seedFinalLeagueSeason stores a season whose last stage is a league with one
// played match, the away team leading its table.
func seedFinalLeagueSeason(t *testing.T, db *sqlx.DB) {
	t.Helper()

	mustExec(t, db, `INSERT INTO country (country_code, name) VALUES ('BRA', 'Brazil')`)
	mustExec(t, db, `INSERT INTO confederation (confederation_code, name, country_code) VALUES ('CONMEBOL', 'CONMEBOL', 'BRA')`)
	mustExec(t, db, `INSERT INTO stadium (stadium_id, name) VALUES (0, 'Test Stadium')`)
	mustExec(t, db, `INSERT INTO competition (competition_id, name) VALUES (17, 'FIFA World Cup')`)
	mustExec(t, db, `INSERT INTO season (season_id, competition_id, name) VALUES ($1, 17, 'Brazil 1950')`, recomputeSeasonID)
	mustExec(t, db, `INSERT INTO stage (stage_id, season_id, competition_id, name, type, "order")
		VALUES (285073, $1, 17, 'Final Round', 'League', 2)`, recomputeSeasonID)

	for _, id := range []uint{recomputeHomeID, recomputeAwayID} {
		mustExec(t, db, `INSERT INTO team (team_id, country_code, confederation_code, name) VALUES ($1, 'BRA', 'CONMEBOL', 'Team')`, id)
	}

	mustExec(t, db, `INSERT INTO match (match_id, competition_id, season_id, stage_id, date, local_date, home_team_id,
		away_team_id, regular_score_home, regular_score_away, stadium_id, match_status)
		VALUES (1, 17, $1, 285073, '1950-07-16T16:00:00Z', '1950-07-16T16:00:00Z', $2, $3, 1, 2, 0, 'Played')`,
		recomputeSeasonID, recomputeHomeID, recomputeAwayID)

	standing := `INSERT INTO standing (season_id, competition_id, stage_id, team_id, position) VALUES ($1, 17, 285073, $2, $3)`
	mustExec(t, db, standing, recomputeSeasonID, recomputeHomeID, 2)
	mustExec(t, db, standing, recomputeSeasonID, recomputeAwayID, 1)
}

// seedRecomputeSeason stores a season with three matches: 1 (2-1 after extra
// time, with an own goal), 2 (0-0, decided on penalties) and 3 (not played).
func seedRecomputeSeason(t *testing.T, db *sqlx.DB) {
	t.Helper()

	mustExec(t, db, `INSERT INTO country (country_code, name) VALUES ('BRA', 'Brazil')`)
	mustExec(t, db, `INSERT INTO confederation (confederation_code, name, country_code) VALUES ('CONMEBOL', 'CONMEBOL', 'BRA')`)
	mustExec(t, db, `INSERT INTO stadium (stadium_id, name) VALUES (0, 'Test Stadium')`)
	mustExec(t, db, `INSERT INTO competition (competition_id, name) VALUES (17, 'FIFA World Cup')`)
	mustExec(t, db, `INSERT INTO season (season_id, competition_id, name) VALUES ($1, 17, 'Qatar 2022')`, recomputeSeasonID)
	mustExec(t, db, `INSERT INTO stage (stage_id, season_id, competition_id, name) VALUES (285073, $1, 17, 'Group')`, recomputeSeasonID)

	for _, id := range []uint{recomputeHomeID, recomputeAwayID} {
		mustExec(t, db, `INSERT INTO team (team_id, country_code, confederation_code, name) VALUES ($1, 'BRA', 'CONMEBOL', 'Team')`, id)
	}

	for _, id := range []uint{scorerOne, scorerTwo, ownGoalPlayer, shootoutPlayer, benchPlayer} {
		mustExec(t, db, `INSERT INTO player (player_id, name) VALUES ($1, 'Player')`, id)
	}

	seedRecomputeMatches(t, db)
	seedRecomputeEvents(t, db)
}

func seedRecomputeMatches(t *testing.T, db *sqlx.DB) {
	t.Helper()

	match := `INSERT INTO match (match_id, competition_id, season_id, stage_id, date, local_date, home_team_id,
		away_team_id, regular_score_home, regular_score_away, penalty_shootout_score_home,
		penalty_shootout_score_away, stadium_id, match_status, attendance)
		VALUES ($1, 17, $2, 285073, $3, $3, $4, $5, $6, $7, $8, $9, 0, $10, $11)`
	mustExec(t, db, match, 1, recomputeSeasonID, "2022-11-20T16:00:00Z", recomputeHomeID, recomputeAwayID, 2, 1, nil, nil, "Played", 60000)
	mustExec(t, db, match, 2, recomputeSeasonID, "2022-11-21T16:00:00Z", recomputeAwayID, recomputeHomeID, 0, 0, 3, 2, "Played", 40000)
	mustExec(t, db, match, 3, recomputeSeasonID, "2022-11-22T16:00:00Z", recomputeHomeID, recomputeAwayID, 0, 0, nil, nil, "Scheduled", 0)
}

func seedRecomputeEvents(t *testing.T, db *sqlx.DB) {
	t.Helper()

	goal := `INSERT INTO match_goal (match_id, competition_id, season_id, stage_id, team_id, sequence, player_id,
		player_team_id, type, minute, period) VALUES ($1, 17, $2, 285073, $3, $4, $5, $6, $7, '1''', $8)`
	mustExec(t, db, goal, 1, recomputeSeasonID, recomputeHomeID, 0, scorerOne, recomputeHomeID, "Goal", "FirstHalf")
	mustExec(t, db, goal, 1, recomputeSeasonID, recomputeHomeID, 1, scorerOne, recomputeHomeID, "Penalty", "SecondHalf")
	mustExec(t, db, goal, 1, recomputeSeasonID, recomputeAwayID, 0, scorerTwo, recomputeAwayID, "Goal", "ExtraFirstHalf")
	mustExec(t, db, goal, 1, recomputeSeasonID, recomputeAwayID, 1, ownGoalPlayer, recomputeHomeID, "Own", "SecondHalf")
	mustExec(t, db, goal, 2, recomputeSeasonID, recomputeHomeID, 0, shootoutPlayer, recomputeHomeID, "Penalty", "PenaltyShootout")
	mustExec(t, db, goal, 2, recomputeSeasonID, recomputeAwayID, 0, shootoutPlayer, recomputeAwayID, "Penalty", "PenaltyShootout")

	booking := `INSERT INTO match_booking (match_id, competition_id, season_id, stage_id, team_id, sequence, player_id,
		card, minute, period) VALUES ($1, 17, $2, 285073, $3, $4, $5, $6, '1''', 'FirstHalf')`
	mustExec(t, db, booking, 1, recomputeSeasonID, recomputeHomeID, 0, scorerOne, "Yellow")
	mustExec(t, db, booking, 1, recomputeSeasonID, recomputeHomeID, 1, scorerOne, "DoubleYellow")
	mustExec(t, db, booking, 2, recomputeSeasonID, recomputeAwayID, 0, scorerTwo, "Red")

	// FIFA's 2026 lineups carry no field_status, so appearances come from the
	// starters plus the substitutions.
	player := `INSERT INTO match_player (match_id, competition_id, season_id, stage_id, team_id, sequence, player_id,
		status, field_status) VALUES (1, 17, $1, 285073, $2, $3, $4, $5, 'Unknown')`
	mustExec(t, db, player, recomputeSeasonID, recomputeHomeID, 0, scorerOne, "Start")
	mustExec(t, db, player, recomputeSeasonID, recomputeAwayID, 0, ownGoalPlayer, "Start")
	mustExec(t, db, player, recomputeSeasonID, recomputeAwayID, 1, scorerTwo, "Sub")
	mustExec(t, db, player, recomputeSeasonID, recomputeAwayID, 2, benchPlayer, "Sub")
	mustExec(t, db, `INSERT INTO match_substitution (match_id, competition_id, season_id, stage_id, team_id, sequence,
		player_off_id, player_on_id) VALUES (1, 17, $1, 285073, $2, 0, $3, $4)`,
		recomputeSeasonID, recomputeAwayID, ownGoalPlayer, scorerTwo)

	mustExec(t, db, `INSERT INTO match_assist (match_id, competition_id, season_id, stage_id, team_id, event_id,
		scorer_id, assist_player_id) VALUES (1, 17, $1, 285073, $2, 1, $3, $4)`,
		recomputeSeasonID, recomputeAwayID, scorerTwo, scorerOne)
}

func loadScorers(t *testing.T, db *sqlx.DB) map[uint]scorerRow {
	t.Helper()

	var rows []scorerRow
	if err := db.Select(&rows, `SELECT player_id, goals, assists, penalty_goals, matches_played, rank,
		minutes_played, team_id, source FROM season_top_scorer WHERE season_id = $1`, recomputeSeasonID); err != nil {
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
		recomputeSeasonID); err != nil {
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
