package match

import (
	"context"
	"testing"

	"almanaque/internal/testdb"

	"almanaque/internal/database"
	"almanaque/pkg/football"
)

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestMatchDetails_OwnGoalRoundTrip(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	const (
		matchID  uint = 400235479
		homeID   uint = 43922
		awayID   uint = 43976
		homeGoal uint = 1
		awayGoal uint = 2
		ownGoal  uint = 3 // plays for home, puts the ball in his own net
	)

	db := testdb.Open(t)
	repository := database.NewPostgres(db)

	testdb.Exec(t, db, `INSERT INTO country (country_code, name) VALUES ('BRA', 'Brazil')`)
	testdb.Exec(t, db, `INSERT INTO confederation (confederation_code, name, country_code) VALUES ('CONMEBOL', 'CONMEBOL', 'BRA')`)
	testdb.Exec(t, db, `INSERT INTO stadium (stadium_id, name) VALUES (0, 'Test Stadium')`)
	testdb.Exec(t, db, `INSERT INTO competition (competition_id, name) VALUES (17, 'FIFA World Cup')`)
	testdb.Exec(t, db, `INSERT INTO season (season_id, competition_id, name) VALUES (255711, 17, 'Qatar 2022')`)
	testdb.Exec(t, db, `INSERT INTO stage (stage_id, season_id, competition_id, name) VALUES (285073, 255711, 17, 'Group')`)
	testdb.Exec(t, db, `INSERT INTO team (team_id, country_code, confederation_code, name) VALUES ($1, 'BRA', 'CONMEBOL', 'Home')`, homeID)
	testdb.Exec(t, db, `INSERT INTO team (team_id, country_code, confederation_code, name) VALUES ($1, 'BRA', 'CONMEBOL', 'Away')`, awayID)

	for _, playerID := range []uint{homeGoal, awayGoal, ownGoal} {
		testdb.Exec(t, db, `INSERT INTO player (player_id, name) VALUES ($1, 'Player')`, playerID)
	}

	key := football.MatchKey{MatchID: matchID, CompetitionID: 17, SeasonID: 255711, StageID: 285073}
	match := football.Match{
		MatchKey: key,
		HomeTeam: football.MatchTeam{TeamID: homeID},
		AwayTeam: football.MatchTeam{TeamID: awayID},
	}
	if err := repository.SaveMatch(context.Background(), match); err != nil {
		t.Fatal(err)
	}

	// FIFA nests an own goal under the credited team's Goals, with IdTeam
	// set to the scorer's own team: here the away sheet lists a goal whose
	// TeamID is the home team.
	details := football.MatchDetails{
		MatchKey: key,
		HomeTeam: football.TeamSheet{
			TeamID: homeID,
			// GetMatchDetails reports a match with no players as not found.
			Players: []football.MatchPlayerDetails{{PlayerID: homeGoal, Order: 0}},
			Goals: []football.MatchGoalDetails{
				{MatchEvent: football.MatchEvent{TeamID: homeID, Order: 0, Minute: "10'", Period: football.FirstHalf}, PlayerID: homeGoal, Type: football.GoalTypeGoal},
			},
		},
		AwayTeam: football.TeamSheet{
			TeamID: awayID,
			Goals: []football.MatchGoalDetails{
				{MatchEvent: football.MatchEvent{TeamID: awayID, Order: 0, Minute: "20'", Period: football.FirstHalf}, PlayerID: awayGoal, Type: football.GoalTypeGoal},
				{MatchEvent: football.MatchEvent{TeamID: homeID, Order: 1, Minute: "30'", Period: football.FirstHalf}, PlayerID: ownGoal, Type: football.GoalTypeOwn},
			},
		},
	}
	if err := repository.SaveMatchDetails(context.Background(), details); err != nil {
		t.Fatal(err)
	}

	got, err := repository.GetMatchDetails(context.Background(), matchID)
	if err != nil {
		t.Fatal(err)
	}

	if len(got.HomeTeam.Goals) != 1 {
		t.Fatalf("home goals = %d, want 1", len(got.HomeTeam.Goals))
	}

	if len(got.AwayTeam.Goals) != 2 {
		t.Fatalf("away goals = %d, want 2 (own goal credited to away)", len(got.AwayTeam.Goals))
	}

	own := got.AwayTeam.Goals[1]
	if own.Type != football.GoalTypeOwn || own.PlayerID != ownGoal {
		t.Errorf("away goal[1] = %+v, want the own goal by player %d", own, ownGoal)
	}

	if own.TeamID != homeID {
		t.Errorf("own goal TeamID = %d, want %d (the scorer's team, as FIFA sends it)", own.TeamID, homeID)
	}
}
