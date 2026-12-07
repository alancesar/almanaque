package usecase

import (
	"context"
	"errors"
	"testing"

	"fifa-dataset/internal/database"
	"fifa-dataset/pkg/football"
)

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestReadLookups_Execute(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	const seasonID uint = 255711

	db := newBackfillDB(t)
	repository := database.NewPostgres(db)
	ctx := context.Background()

	seedWorldCup(t, repository)
	mustExec(t, db, `INSERT INTO stage (stage_id, season_id, competition_id, name, start_date, end_date, type, "order", created_at, updated_at)
		VALUES (285077, $1, 17, 'Final', '2022-12-18', '2022-12-18', 'Knockout', 6, now(), now())`, seasonID)
	mustExec(t, db, `INSERT INTO stadium (stadium_id, name, city_id, created_at, updated_at) VALUES (0, 'Test Stadium', NULL, now(), now())`)
	mustExec(t, db, `INSERT INTO player (player_id, name, short_name, birth_date, weight, height, created_at, updated_at) VALUES
		(10, 'Lionel MESSI', 'MESSI', '1987-06-24', 0, 0, now(), now()),
		(11, 'Emiliano MARTINEZ', 'MARTINEZ', '1992-09-02', 0, 0, now(), now()),
		(12, 'Squad Without Number', 'NONUM', '2000-01-01', 0, 0, now(), now())`)
	mustExec(t, db, `INSERT INTO squad_player (team_id, player_id, season_id, jersey_num, position) VALUES
		(1, 12, $1, NULL, 'Defender'), (1, 10, $1, 10, 'Forward'), (1, 11, $1, 23, 'Goalkeeper')`, seasonID)

	saveReadModelMatch(t, repository, 1, 285077, 80000, 1)

	match, err := NewGetMatch(repository).Execute(ctx, 1)
	if err != nil || match.MatchID != 1 {
		t.Errorf("GetMatch = %+v, %v, want match 1", match, err)
	}

	team, err := NewGetTeam(repository).Execute(ctx, 1)
	if err != nil || team.Name != "Argentina" {
		t.Errorf("GetTeam = %+v, %v, want Argentina", team, err)
	}

	assertLookupSquad(t, repository, seasonID)

	assertLookupsNotFound(t, repository, seasonID)
}

func assertLookupSquad(t *testing.T, repository *database.Postgres, seasonID uint) {
	t.Helper()

	squad, err := NewGetSquad(repository).Execute(context.Background(), 1, seasonID)
	if err != nil {
		t.Fatal(err)
	}

	if squad.CompetitionID != 17 || squad.SeasonID != seasonID || squad.TeamID != 1 || len(squad.Players) != 3 {
		t.Fatalf("squad = %+v, want team 1 in competition 17 with 3 players", squad)
	}

	if first := squad.Players[0]; first.Name != "Lionel MESSI" || first.JerseyNum == nil || *first.JerseyNum != 10 {
		t.Errorf("first player = %+v, want Messi #10", first)
	}

	if last := squad.Players[2]; last.PlayerID != 12 || last.JerseyNum != nil {
		t.Errorf("last player = %+v, want the player without a number last", last)
	}
}

func assertLookupsNotFound(t *testing.T, repository *database.Postgres, seasonID uint) {
	t.Helper()

	ctx := context.Background()

	if _, err := NewGetMatch(repository).Execute(ctx, 999); !errors.Is(err, football.ErrRecordNotFound) {
		t.Errorf("GetMatch unknown error = %v, want ErrRecordNotFound", err)
	}

	if _, err := NewGetTeam(repository).Execute(ctx, 999); !errors.Is(err, football.ErrRecordNotFound) {
		t.Errorf("GetTeam unknown error = %v, want ErrRecordNotFound", err)
	}

	if _, err := NewGetSquad(repository).Execute(ctx, 2, seasonID); !errors.Is(err, football.ErrRecordNotFound) {
		t.Errorf("GetSquad without squad error = %v, want ErrRecordNotFound", err)
	}

	if _, err := NewGetMatchDetails(repository).Execute(ctx, 999); !errors.Is(err, football.ErrRecordNotFound) {
		t.Errorf("GetMatchDetails unknown error = %v, want ErrRecordNotFound", err)
	}
}
