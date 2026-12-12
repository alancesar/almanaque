package usecase

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"fifa-dataset/internal/database"
	"fifa-dataset/pkg/football"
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

	db := newBackfillDB(t)
	repository := database.NewPostgres(db)

	mustExec(t, db, `INSERT INTO country (country_code, name) VALUES ('BRA', 'Brazil')`)
	mustExec(t, db, `INSERT INTO confederation (confederation_code, name, country_code) VALUES ('CONMEBOL', 'CONMEBOL', 'BRA')`)
	mustExec(t, db, `INSERT INTO stadium (stadium_id, name) VALUES (0, 'Test Stadium')`)
	mustExec(t, db, `INSERT INTO competition (competition_id, name) VALUES (103, 'FIFA Women''s World Cup')`)
	mustExec(t, db, `INSERT INTO season (season_id, competition_id, name) VALUES ($1, 103, 'Brazil 2027')`, seasonID)
	mustExec(t, db, `INSERT INTO stage (stage_id, season_id, competition_id, name) VALUES ($1, $2, 103, 'First Stage')`, stageID, seasonID)
	mustExec(t, db, `INSERT INTO team (team_id, country_code, confederation_code, name) VALUES ($1, 'BRA', 'CONMEBOL', 'Brazil')`, knownHome)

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

	got, err := repository.GetMatchByID(context.Background(), upcoming.MatchID)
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
	if err := db.QueryRow(`SELECT regular_score_home IS NULL, away_team_id IS NULL FROM match WHERE match_id = 1`).Scan(&scoreNull, &awayNull); err != nil {
		t.Fatal(err)
	}

	if !scoreNull.Bool || !awayNull.Bool {
		t.Errorf("score null = %v, away team null = %v, want both true", scoreNull.Bool, awayNull.Bool)
	}

	var playedScoreNull bool
	if err := db.QueryRow(`SELECT regular_score_home IS NULL FROM match WHERE match_id = 2`).Scan(&playedScoreNull); err != nil {
		t.Fatal(err)
	}

	if playedScoreNull {
		t.Error("played match stored a NULL score, want 0")
	}

	entries, err := repository.ListMatches(context.Background(), football.MatchFilter{SeasonID: seasonID})
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 2 {
		t.Fatalf("len(ListMatches) = %d, want 2", len(entries))
	}
}
