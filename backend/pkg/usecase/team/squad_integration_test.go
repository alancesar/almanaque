package team

import (
	"context"
	"errors"
	"testing"

	"almanaque/internal/testdb"

	"almanaque/internal/database"
	"almanaque/pkg/apperr"
	"almanaque/pkg/football"

	"github.com/jmoiron/sqlx"
)

const (
	squadSeasonID uint = 255711
	squadHomeID   uint = 43922
	squadAwayID   uint = 43976
	squadScorer   uint = 1 // goal + penalty and captain in match 1, a substitute in the last one
	squadOwnGoal  uint = 2 // away player whose own goal is credited to home
	squadCaptain  uint = 3 // starter in both matches, captain of the last one
	squadShootout uint = 4 // shootout kick and a goal in an unplayed match only
	squadUnused   uint = 5 // registered, never plays
)

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestSquad_GoalsExcludeShootoutOwnGoalsAndUnplayedMatches(t *testing.T) {
	squad := seededSquad(t, squadHomeID)

	want := map[uint]uint{squadScorer: 2, squadCaptain: 0, squadShootout: 0, squadUnused: 0}
	for _, p := range squad.Players {
		if p.Goals != want[p.PlayerID] {
			t.Errorf("player %d goals = %d, want %d", p.PlayerID, p.Goals, want[p.PlayerID])
		}
	}

	away := seededSquad(t, squadAwayID)
	if len(away.Players) != 1 || away.Players[0].Goals != 0 {
		t.Errorf("away squad = %+v, want the own-goal player with no goals", away.Players)
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestSquad_StartersAndCaptainComeFromTheLastPlayedMatch(t *testing.T) {
	squad := seededSquad(t, squadHomeID)

	started := map[uint]bool{}
	captain := map[uint]bool{}

	for _, p := range squad.Players {
		started[p.PlayerID] = p.Started
		captain[p.PlayerID] = p.Captain
	}

	// match 2 is the last played one; the unplayed match 3 must not count.
	if !started[squadCaptain] || !captain[squadCaptain] {
		t.Errorf("player %d started=%v captain=%v, want both", squadCaptain, started[squadCaptain], captain[squadCaptain])
	}

	if started[squadScorer] || captain[squadScorer] {
		t.Errorf("player %d started=%v captain=%v, want neither (only match 1)", squadScorer, started[squadScorer], captain[squadScorer])
	}

	if started[squadShootout] || started[squadUnused] {
		t.Errorf("started = %v, want only the last played match's lineup", started)
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestSquad_ListsEveryRegisteredPlayer(t *testing.T) {
	squad := seededSquad(t, squadHomeID)

	if len(squad.Players) != 4 {
		t.Errorf("players = %d, want the 4 registered ones", len(squad.Players))
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestSquad_IncludesPlayersWhoPlayedButFIFAOmitted(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	db := testdb.Open(t)
	seedSquadSeason(t, db)

	// A player the squads endpoint left out, who still played for the home team
	// in both matches (shirt 9, then 10) and scored in the first.
	const omitted uint = 6

	testdb.Exec(t, db, `INSERT INTO player (player_id, name) VALUES ($1, 'Omitted')`, omitted)

	player := `INSERT INTO match_player (match_id, competition_id, season_id, stage_id, team_id, sequence, player_id,
		status, shirt_number, "position") VALUES ($1, 17, $2, 285073, $3, 5, $4, 'Sub', $5, 'Forward')`
	testdb.Exec(t, db, player, 1, squadSeasonID, squadHomeID, omitted, 9)
	testdb.Exec(t, db, player, 2, squadSeasonID, squadHomeID, omitted, 10)
	testdb.Exec(t, db, `INSERT INTO match_goal (match_id, competition_id, season_id, stage_id, team_id, sequence, player_id,
		player_team_id, type, minute, period) VALUES (1, 17, $1, 285073, $2, 9, $3, $2, 'Goal', '70', 'SecondHalf')`,
		squadSeasonID, squadHomeID, omitted)

	squad, err := database.NewPostgres(db).GetSquadByTeamAndSeasonID(t.Context(), squadHomeID, squadSeasonID)
	if err != nil {
		t.Fatal(err)
	}

	if len(squad.Players) != 5 {
		t.Fatalf("players = %d, want the 4 registered ones and the omitted one", len(squad.Players))
	}

	var got football.SquadPlayer

	for _, p := range squad.Players {
		if p.PlayerID == omitted {
			got = p
		}
	}

	if got.PlayerID != omitted {
		t.Fatalf("player %d is missing from the squad: %+v", omitted, squad.Players)
	}

	if got.JerseyNum == nil || *got.JerseyNum != 10 || got.Position != football.Forward || got.Goals != 1 || got.Name != "Omitted" {
		t.Errorf("omitted player = %+v, want shirt 10 (latest match), Forward, 1 goal, named", got)
	}

	// FIFA's list is untouched: the player is derived, not stored as registered.
	testdb.AssertCount(t, db, "squad_player", 5)

	// A team with neither a squad nor a match still has none.
	if _, err := database.NewPostgres(db).GetSquadByTeamAndSeasonID(t.Context(), 999, squadSeasonID); !errors.Is(err, apperr.ErrRecordNotFound) {
		t.Errorf("unknown team err = %v, want ErrRecordNotFound", err)
	}
}

func seededSquad(t *testing.T, teamID uint) football.Squad {
	t.Helper()

	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	db := testdb.Open(t)
	seedSquadSeason(t, db)

	squad, err := database.NewPostgres(db).GetSquadByTeamAndSeasonID(context.Background(), teamID, squadSeasonID)
	if err != nil {
		t.Fatal(err)
	}

	return squad
}

func seedSquadSeason(t *testing.T, db *sqlx.DB) {
	t.Helper()

	testdb.Exec(t, db, `INSERT INTO country (country_code, name) VALUES ('BRA', 'Brazil')`)
	testdb.Exec(t, db, `INSERT INTO confederation (confederation_code, name, country_code) VALUES ('CONMEBOL', 'CONMEBOL', 'BRA')`)
	testdb.Exec(t, db, `INSERT INTO stadium (stadium_id, name) VALUES (0, 'Test Stadium')`)
	testdb.Exec(t, db, `INSERT INTO competition (competition_id, name) VALUES (17, 'FIFA World Cup')`)
	testdb.Exec(t, db, `INSERT INTO season (season_id, competition_id, name) VALUES ($1, 17, 'Qatar 2022')`, squadSeasonID)
	testdb.Exec(t, db, `INSERT INTO stage (stage_id, season_id, competition_id, name) VALUES (285073, $1, 17, 'Group')`, squadSeasonID)

	for _, id := range []uint{squadHomeID, squadAwayID} {
		testdb.Exec(t, db, `INSERT INTO team (team_id, country_code, confederation_code, name) VALUES ($1, 'BRA', 'CONMEBOL', 'Team')`, id)
	}

	for _, id := range []uint{squadScorer, squadOwnGoal, squadCaptain, squadShootout, squadUnused} {
		testdb.Exec(t, db, `INSERT INTO player (player_id, name) VALUES ($1, 'Player')`, id)
	}

	squadPlayer := `INSERT INTO squad_player (team_id, player_id, season_id) VALUES ($1, $2, $3)`
	for _, id := range []uint{squadScorer, squadCaptain, squadShootout, squadUnused} {
		testdb.Exec(t, db, squadPlayer, squadHomeID, id, squadSeasonID)
	}

	testdb.Exec(t, db, squadPlayer, squadAwayID, squadOwnGoal, squadSeasonID)

	seedSquadMatches(t, db)
	seedSquadEvents(t, db)
}

func seedSquadMatches(t *testing.T, db *sqlx.DB) {
	t.Helper()

	match := `INSERT INTO match (match_id, competition_id, season_id, stage_id, date, local_date, home_team_id,
		away_team_id, regular_score_home, regular_score_away, stadium_id, match_status)
		VALUES ($1, 17, $2, 285073, $3, $3, $4, $5, $6, $7, 0, $8)`
	testdb.Exec(t, db, match, 1, squadSeasonID, "2022-11-20T16:00:00Z", squadHomeID, squadAwayID, 3, 0, "Played")
	testdb.Exec(t, db, match, 2, squadSeasonID, "2022-11-24T16:00:00Z", squadAwayID, squadHomeID, 0, 0, "Played")
	testdb.Exec(t, db, match, 3, squadSeasonID, "2022-11-28T16:00:00Z", squadHomeID, squadAwayID, nil, nil, "ToBePlayed")
}

func seedSquadEvents(t *testing.T, db *sqlx.DB) {
	t.Helper()

	goal := `INSERT INTO match_goal (match_id, competition_id, season_id, stage_id, team_id, sequence, player_id,
		player_team_id, type, minute, period) VALUES ($1, 17, $2, 285073, $3, $4, $5, $6, $7, '1''', $8)`
	testdb.Exec(t, db, goal, 1, squadSeasonID, squadHomeID, 0, squadScorer, squadHomeID, "Goal", "FirstHalf")
	testdb.Exec(t, db, goal, 1, squadSeasonID, squadHomeID, 1, squadScorer, squadHomeID, "Penalty", "SecondHalf")
	testdb.Exec(t, db, goal, 1, squadSeasonID, squadHomeID, 2, squadOwnGoal, squadAwayID, "Own", "SecondHalf")
	testdb.Exec(t, db, goal, 2, squadSeasonID, squadHomeID, 0, squadShootout, squadHomeID, "Penalty", "PenaltyShootout")
	testdb.Exec(t, db, goal, 3, squadSeasonID, squadHomeID, 0, squadShootout, squadHomeID, "Goal", "FirstHalf")

	player := `INSERT INTO match_player (match_id, competition_id, season_id, stage_id, team_id, sequence, player_id,
		status, captain) VALUES ($1, 17, $2, 285073, $3, $4, $5, $6, $7)`
	testdb.Exec(t, db, player, 1, squadSeasonID, squadHomeID, 0, squadScorer, "Start", true)
	testdb.Exec(t, db, player, 1, squadSeasonID, squadHomeID, 1, squadCaptain, "Start", false)
	testdb.Exec(t, db, player, 2, squadSeasonID, squadHomeID, 0, squadCaptain, "Start", true)
	testdb.Exec(t, db, player, 2, squadSeasonID, squadHomeID, 1, squadScorer, "Sub", false)
	testdb.Exec(t, db, player, 3, squadSeasonID, squadHomeID, 0, squadShootout, "Start", true)
}
