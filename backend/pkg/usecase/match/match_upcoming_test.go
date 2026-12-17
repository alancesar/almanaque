package match

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"almanaque/internal/testdb"

	"almanaque/internal/database"
	"almanaque/pkg/football"

	"github.com/jmoiron/sqlx"
)

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestSaveMatches_UpcomingWithUndecidedTeams(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	const (
		seasonID  uint = 289120
		stageID   uint = 289127
		knownHome uint = 1882881
	)

	db := testdb.Open(t)
	repository := database.NewPostgres(db)

	testdb.Exec(t, db, `INSERT INTO country (country_code, name) VALUES ('BRA', 'Brazil')`)
	testdb.Exec(t, db, `INSERT INTO confederation (confederation_code, name, country_code) VALUES ('CONMEBOL', 'CONMEBOL', 'BRA')`)
	testdb.Exec(t, db, `INSERT INTO stadium (stadium_id, name) VALUES (0, 'Test Stadium')`)
	testdb.Exec(t, db, `INSERT INTO competition (competition_id, name) VALUES (103, 'FIFA Women''s World Cup')`)
	testdb.Exec(t, db, `INSERT INTO season (season_id, competition_id, name) VALUES ($1, 103, 'Brazil 2027')`, seasonID)
	testdb.Exec(t, db, `INSERT INTO stage (stage_id, season_id, competition_id, name) VALUES ($1, $2, 103, 'First Stage')`, stageID, seasonID)
	testdb.Exec(t, db, `INSERT INTO team (team_id, country_code, confederation_code, name) VALUES ($1, 'BRA', 'CONMEBOL', 'Brazil')`, knownHome)

	key := football.MatchKey{CompetitionID: 103, SeasonID: seasonID, StageID: stageID}

	upcoming := football.Match{
		MatchKey:        football.MatchKey{MatchID: 1, CompetitionID: 103, SeasonID: seasonID, StageID: stageID},
		Date:            time.Date(2027, 6, 25, 23, 0, 0, 0, time.UTC),
		HomeTeam:        football.MatchTeam{TeamID: knownHome},
		PlaceHolderHome: new("A3"),
		PlaceHolderAway: new("A4 - PO 1 (AUT/SLV)"),
		MatchStatus:     football.MatchStatusToBePlayed,
	}
	// A played 0-0 draw must keep its zeros: only an unplayed match has no score.
	played := football.Match{
		MatchKey:    football.MatchKey{MatchID: 2, CompetitionID: key.CompetitionID, SeasonID: seasonID, StageID: stageID},
		Date:        time.Date(2027, 6, 24, 19, 0, 0, 0, time.UTC),
		HomeTeam:    football.MatchTeam{TeamID: knownHome},
		MatchStatus: football.MatchStatusPlayed,
	}

	if err := repository.SaveMatches(context.Background(), []football.Match{upcoming, played}); err != nil {
		t.Fatal(err)
	}

	assertUpcomingRow(t, db, repository, upcoming.MatchID, knownHome)
	assertUpcomingReads(t, db, repository, seasonID, upcoming.MatchID, knownHome)
}

func assertUpcomingReads(t *testing.T, db *sqlx.DB, repository *database.Postgres, seasonID, upcomingID, knownHome uint) {
	t.Helper()

	entries, err := repository.ListMatches(context.Background(), football.MatchFilter{SeasonID: seasonID})
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 2 {
		t.Fatalf("len(ListMatches) = %d, want 2", len(entries))
	}

	toBePlayed := football.MatchStatusToBePlayed

	entries, err = repository.ListMatches(context.Background(), football.MatchFilter{SeasonID: seasonID, Status: &toBePlayed})
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 1 || entries[0].MatchID != upcomingID || entries[0].Home.TeamID != knownHome || entries[0].Away.TeamID != 0 {
		t.Errorf("ListMatches(ToBePlayed) = %+v, want only the upcoming match with an undecided away side", entries)
	}

	// Counts only see matches that were played.
	competitions, err := repository.ListCompetitions(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	if len(competitions) != 1 || competitions[0].Matches != 1 {
		t.Errorf("ListCompetitions = %+v, want one competition with 1 played match", competitions)
	}

	testdb.Exec(t, db, `UPDATE season SET start_date = now() + interval '30 days' WHERE season_id = $1`, seasonID)

	seasons, err := repository.ListSeasons(context.Background(), 103)
	if err != nil {
		t.Fatal(err)
	}

	if len(seasons) != 1 || !seasons[0].Upcoming {
		t.Errorf("ListSeasons = %+v, want the season flagged Upcoming", seasons)
	}
}

func assertUpcomingRow(t *testing.T, db *sqlx.DB, repository *database.Postgres, upcomingID, knownHome uint) {
	t.Helper()

	got, err := repository.GetMatchByID(context.Background(), upcomingID)
	if err != nil {
		t.Fatal(err)
	}

	if got.HomeTeam.TeamID != knownHome || got.AwayTeam.TeamID != 0 {
		t.Errorf("teams = %d v %d, want %d v 0", got.HomeTeam.TeamID, got.AwayTeam.TeamID, knownHome)
	}

	if got.MatchStatus != football.MatchStatusToBePlayed || got.PlaceHolderAway == nil || *got.PlaceHolderAway != "A4 - PO 1 (AUT/SLV)" {
		t.Errorf("match = %+v, want ToBePlayed with the away placeholder kept", got)
	}

	var scoreNull, awayNull sql.NullBool
	if err := db.QueryRowContext(context.Background(), `SELECT regular_score_home IS NULL, away_team_id IS NULL FROM match WHERE match_id = 1`).Scan(&scoreNull, &awayNull); err != nil {
		t.Fatal(err)
	}

	if !scoreNull.Bool || !awayNull.Bool {
		t.Errorf("score null = %v, away team null = %v, want both true", scoreNull.Bool, awayNull.Bool)
	}

	var playedScoreNull bool
	if err := db.QueryRowContext(context.Background(), `SELECT regular_score_home IS NULL FROM match WHERE match_id = 2`).Scan(&playedScoreNull); err != nil {
		t.Fatal(err)
	}

	if playedScoreNull {
		t.Error("played match stored a NULL score, want 0")
	}
}
