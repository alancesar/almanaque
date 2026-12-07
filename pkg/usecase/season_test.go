package usecase

import (
	"context"
	"errors"
	"testing"

	"fifa-dataset/internal/database"
	"fifa-dataset/pkg/football"
)

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestListSeasons_Execute(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	const (
		competitionID uint = 17
		qatarID       uint = 255711
		unplayedID    uint = 285023
		argentinaID   uint = 1
		franceID      uint = 2
		croatiaID     uint = 3
	)

	db := newBackfillDB(t)
	repository := database.NewPostgres(db)
	ctx := context.Background()

	mustExec(t, db, `INSERT INTO country (country_code, name) VALUES ('ARG', 'Argentina'), ('QAT', 'Qatar'), ('USA', 'United States')`)
	mustExec(t, db, `INSERT INTO confederation (confederation_code, name, country_code) VALUES ('CONMEBOL', 'CONMEBOL', 'ARG')`)

	for _, team := range []struct {
		id   uint
		name string
	}{{argentinaID, "Argentina"}, {franceID, "France"}, {croatiaID, "Croatia"}} {
		mustExec(t, db, `INSERT INTO team (team_id, country_code, confederation_code, name) VALUES ($1, 'ARG', 'CONMEBOL', $2)`, team.id, team.name)
	}

	mustExec(t, db, `INSERT INTO city (city_id, name, country_code) VALUES (1, 'Lusail', 'QAT'), (2, 'Miami', 'USA')`)
	mustExec(t, db, `INSERT INTO stadium (stadium_id, name, city_id) VALUES (1, 'Lusail Stadium', 1), (2, 'Hard Rock', 2)`)
	mustExec(t, db, `INSERT INTO competition (competition_id, name) VALUES ($1, 'FIFA World Cup'), (300, 'Empty Cup')`, competitionID)
	mustExec(t, db, `INSERT INTO season (season_id, competition_id, name) VALUES ($1, $2, 'Qatar 2022'), ($3, $2, '2026')`, qatarID, competitionID, unplayedID)

	// Qatar 2022: groups, a third-place play-off (lower order) and the final.
	// 2026 is the newer season by its first stage's start date.
	mustExec(t, db, `
		INSERT INTO stage (stage_id, season_id, competition_id, name, start_date, type, "order") VALUES
			(1, $1, $3, 'First Stage', '2022-11-20', 'GroupStage', 1),
			(2, $1, $3, 'Play-off for third place', '2022-12-17', 'Knockout', 6),
			(3, $1, $3, 'Final', '2022-12-18', 'Knockout', 7),
			(4, $2, $3, 'First Stage', '2026-06-11', 'GroupStage', 1)`, qatarID, unplayedID, competitionID)

	saveSeasonMatch(t, repository, 10, qatarID, 1, 1, nil)
	saveSeasonMatch(t, repository, 11, qatarID, 1, 1, nil)
	saveSeasonMatch(t, repository, 12, qatarID, 2, 1, new(croatiaID))
	saveSeasonMatch(t, repository, 13, qatarID, 3, 2, new(argentinaID))
	saveSeasonMatch(t, repository, 20, unplayedID, 4, 2, nil)

	got, err := NewListSeasons(repository).Execute(ctx, competitionID)
	if err != nil {
		t.Fatal(err)
	}

	assertSeasons(t, got, argentinaID, unplayedID, qatarID)

	empty, err := NewListSeasons(repository).Execute(ctx, 300)
	if err != nil || empty == nil || len(empty) != 0 {
		t.Errorf("competition without seasons = %+v, %v, want an empty slice", empty, err)
	}

	if _, err := NewListSeasons(repository).Execute(ctx, 999); !errors.Is(err, football.ErrRecordNotFound) {
		t.Errorf("unknown competition err = %v, want ErrRecordNotFound", err)
	}
}

func saveSeasonMatch(t *testing.T, repository *database.Postgres, matchID, seasonID, stageID, stadiumID uint, winnerID *uint) {
	t.Helper()

	match := football.Match{
		MatchKey: football.MatchKey{MatchID: matchID, CompetitionID: 17, SeasonID: seasonID, StageID: stageID},
		HomeTeam: football.MatchTeam{TeamID: 1},
		AwayTeam: football.MatchTeam{TeamID: 2},
		Stadium:  football.Stadium{StadiumID: stadiumID},
		WinnerID: winnerID,
	}
	if err := repository.SaveMatch(context.Background(), match); err != nil {
		t.Fatal(err)
	}
}

func assertSeasons(t *testing.T, got []football.SeasonSummary, argentinaID, unplayedID, qatarID uint) {
	t.Helper()

	if len(got) != 2 || got[0].SeasonID != unplayedID || got[1].SeasonID != qatarID {
		t.Fatalf("seasons = %+v, want 2026 then Qatar 2022", got)
	}

	if got[0].Champion != nil {
		t.Errorf("unfinished season champion = %+v, want nil", got[0].Champion)
	}

	if len(got[0].Hosts) != 1 || got[0].Hosts[0].CountryCode != "USA" {
		t.Errorf("2026 hosts = %+v, want USA", got[0].Hosts)
	}

	if got[1].Champion == nil || got[1].Champion.TeamID != argentinaID {
		t.Errorf("Qatar 2022 champion = %+v, want the final's winner %d, not the third-place one", got[1].Champion, argentinaID)
	}

	if len(got[1].Hosts) != 2 || got[1].Hosts[0].CountryCode != "QAT" || got[1].Hosts[1].CountryCode != "USA" {
		t.Errorf("Qatar 2022 hosts = %+v, want QAT (3 matches) then USA (1)", got[1].Hosts)
	}
}
