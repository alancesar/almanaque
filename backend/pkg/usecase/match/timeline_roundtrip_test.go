package match

import (
	"context"
	"errors"
	"testing"

	"almanaque/internal/testdb"

	"almanaque/internal/database"
	"almanaque/pkg/apperr"
	"almanaque/pkg/football"
)

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestMatchTimeline_RoundTrip(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	const (
		matchID      uint = 400128145
		emptyMatchID uint = 400128146
		homeID       uint = 43922
		awayID       uint = 43976
		taker        uint = 1
		keeper       uint = 2
		assister     uint = 3
	)

	db := testdb.Open(t)
	repository := database.NewPostgres(db)
	ctx := context.Background()

	testdb.Exec(t, db, `INSERT INTO country (country_code, name) VALUES ('BRA', 'Brazil')`)
	testdb.Exec(t, db, `INSERT INTO confederation (confederation_code, name, country_code) VALUES ('CONMEBOL', 'CONMEBOL', 'BRA')`)
	testdb.Exec(t, db, `INSERT INTO stadium (stadium_id, name) VALUES (0, 'Test Stadium')`)
	testdb.Exec(t, db, `INSERT INTO competition (competition_id, name) VALUES (17, 'FIFA World Cup')`)
	testdb.Exec(t, db, `INSERT INTO season (season_id, competition_id, name) VALUES (255711, 17, 'Qatar 2022')`)
	testdb.Exec(t, db, `INSERT INTO stage (stage_id, season_id, competition_id, name) VALUES (285073, 255711, 17, 'Final')`)
	testdb.Exec(t, db, `INSERT INTO team (team_id, country_code, confederation_code, name) VALUES ($1, 'BRA', 'CONMEBOL', 'Home')`, homeID)
	testdb.Exec(t, db, `INSERT INTO team (team_id, country_code, confederation_code, name) VALUES ($1, 'BRA', 'CONMEBOL', 'Away')`, awayID)

	for _, playerID := range []uint{taker, keeper, assister} {
		testdb.Exec(t, db, `INSERT INTO player (player_id, name) VALUES ($1, 'Player')`, playerID)
	}

	for _, id := range []uint{matchID, emptyMatchID} {
		match := football.Match{
			MatchKey: football.MatchKey{MatchID: id, CompetitionID: 17, SeasonID: 255711, StageID: 285073},
			HomeTeam: football.MatchTeam{TeamID: homeID},
			AwayTeam: football.MatchTeam{TeamID: awayID},
		}
		if err := repository.SaveMatch(ctx, match); err != nil {
			t.Fatal(err)
		}
	}

	key := football.MatchKey{MatchID: matchID, CompetitionID: 17, SeasonID: 255711, StageID: 285073}
	keeperID := keeper

	// Saved out of kick order on purpose: reading must sort by Order.
	timeline := football.MatchTimeline{
		MatchKey: key,
		Penalties: []football.MatchPenalty{
			{
				MatchEvent: football.MatchEvent{TeamID: awayID, Order: 1, Minute: "120'", Period: football.PenaltyShootout},
				EventID:    12, PlayerID: taker, Outcome: football.PenaltyOutcomeSaved,
				ShootoutScore: football.Score{Home: 1, Away: 0},
			},
			{
				MatchEvent: football.MatchEvent{TeamID: homeID, Order: 0, Minute: "120'", Period: football.PenaltyShootout},
				EventID:    11, PlayerID: taker, GoalkeeperID: &keeperID,
				Outcome:       football.PenaltyOutcomeScored,
				ShootoutScore: football.Score{Home: 1, Away: 0},
			},
		},
		Assists: []football.MatchAssist{
			{EventID: 5, TeamID: homeID, ScorerID: taker, AssistPlayerID: assister, Minute: "36'", Period: football.FirstHalf},
		},
	}
	if err := repository.SaveMatchTimeline(ctx, timeline); err != nil {
		t.Fatal(err)
	}

	got, err := repository.GetMatchTimeline(ctx, matchID)
	if err != nil {
		t.Fatal(err)
	}

	assertTimeline(t, got, key, keeper, assister)

	empty, err := repository.GetMatchTimeline(ctx, emptyMatchID)
	if err != nil {
		t.Fatalf("match with no timeline rows: %v", err)
	}

	if len(empty.Penalties) != 0 || len(empty.Assists) != 0 {
		t.Errorf("empty timeline = %+v, want no penalties or assists", empty)
	}

	if _, err := repository.GetMatchTimeline(ctx, 999); !errors.Is(err, apperr.ErrRecordNotFound) {
		t.Errorf("unknown match err = %v, want ErrRecordNotFound", err)
	}
}

func assertTimeline(t *testing.T, got football.MatchTimeline, key football.MatchKey, keeper, assister uint) {
	t.Helper()

	if got.MatchKey != key {
		t.Errorf("MatchKey = %+v, want %+v", got.MatchKey, key)
	}

	if len(got.Penalties) != 2 || got.Penalties[0].Order != 0 || got.Penalties[1].Order != 1 {
		t.Fatalf("penalties = %+v, want 2 in kick order", got.Penalties)
	}

	if first := got.Penalties[0]; first.GoalkeeperID == nil || *first.GoalkeeperID != keeper || first.Outcome != football.PenaltyOutcomeScored {
		t.Errorf("penalty[0] = %+v, want scored against goalkeeper %d", first, keeper)
	}

	if second := got.Penalties[1]; second.GoalkeeperID != nil || second.Outcome != football.PenaltyOutcomeSaved || second.Period != football.PenaltyShootout {
		t.Errorf("penalty[1] = %+v, want saved shootout kick with no goalkeeper", second)
	}

	if len(got.Assists) != 1 || got.Assists[0].AssistPlayerID != assister || got.Assists[0].Period != football.FirstHalf {
		t.Errorf("assists = %+v, want the one assist by player %d", got.Assists, assister)
	}
}
