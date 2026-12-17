package season

import (
	"context"
	"errors"
	"testing"
	"time"

	"almanaque/internal/testdb"

	"almanaque/internal/database"
	"almanaque/pkg/apperr"
	"almanaque/pkg/football"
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
		qatarTeamID   uint = 4
		usaTeamID     uint = 3
	)

	db := testdb.Open(t)
	repository := database.NewPostgres(db)
	ctx := context.Background()

	testdb.SeedWorldCup(t, repository)

	testdb.Exec(t, db, `INSERT INTO country (country_code, name, alias, iso2_code, iso3_code, created_at, updated_at) VALUES ('USA', 'United States', 'USA', 'US', 'USA', now(), now())`)
	testdb.Exec(t, db, `INSERT INTO team (team_id, country_code, association_code, confederation_code, name, display_name, short_name, gender, type, created_at, updated_at)
		VALUES (3, 'USA', 'USA', 'FIFA', 'United States', 'USA', 'USA', 'Male', 'Unknown', now(), now())`)
	testdb.Exec(t, db, `INSERT INTO competition (competition_id, name, gender, created_at, updated_at) VALUES (300, 'Empty Cup', 'Male', now(), now())`)

	// Inserted newest first on purpose: listing must sort by start date.
	if err := repository.SaveSeason(ctx, football.Season{
		SeasonID: unplayedID, CompetitionID: competitionID, Name: "2026", Abbreviation: "FWC 2026",
		StartDate: time.Date(2026, 6, 11, 0, 0, 0, 0, time.UTC), EndDate: time.Date(2026, 7, 19, 0, 0, 0, 0, time.UTC),
	}); err != nil {
		t.Fatal(err)
	}

	if err := repository.SaveSeasonChampion(ctx, qatarID, argentinaID); err != nil {
		t.Fatal(err)
	}

	if err := repository.SaveSeasonHostTeams(ctx, qatarID, []uint{qatarTeamID}); err != nil {
		t.Fatal(err)
	}

	// Saved twice: hosts already stored are left alone.
	if err := repository.SaveSeasonHostTeams(ctx, unplayedID, []uint{usaTeamID, qatarTeamID}); err != nil {
		t.Fatal(err)
	}

	if err := repository.SaveSeasonHostTeams(ctx, unplayedID, []uint{usaTeamID}); err != nil {
		t.Fatal(err)
	}

	got, err := NewListSeasons(repository, noHiddenSeasons{}).Execute(ctx, competitionID)
	if err != nil {
		t.Fatal(err)
	}

	assertSeasons(t, got, argentinaID, unplayedID, qatarID)

	empty, err := NewListSeasons(repository, noHiddenSeasons{}).Execute(ctx, 300)
	if err != nil || empty == nil || len(empty) != 0 {
		t.Errorf("competition without seasons = %+v, %v, want an empty slice", empty, err)
	}

	if _, err := NewListSeasons(repository, noHiddenSeasons{}).Execute(ctx, 999); !errors.Is(err, apperr.ErrRecordNotFound) {
		t.Errorf("unknown competition err = %v, want ErrRecordNotFound", err)
	}
}

func assertSeasons(t *testing.T, got []football.SeasonSummary, argentinaID, unplayedID, qatarID uint) {
	t.Helper()

	if len(got) != 2 || got[0].SeasonID != unplayedID || got[1].SeasonID != qatarID {
		t.Fatalf("seasons = %+v, want 2026 then Qatar 2022", got)
	}

	if got[0].Champion != nil {
		t.Errorf("season without a winner has champion %+v, want nil", got[0].Champion)
	}

	if len(got[0].Hosts) != 2 || got[0].Hosts[0].CountryCode != "USA" || got[0].Hosts[1].CountryCode != "QAT" {
		t.Errorf("2026 hosts = %+v, want USA then QAT, by team ID", got[0].Hosts)
	}

	if got[1].Champion == nil || got[1].Champion.TeamID != argentinaID {
		t.Errorf("Qatar 2022 champion = %+v, want team %d", got[1].Champion, argentinaID)
	}

	if len(got[1].Hosts) != 1 || got[1].Hosts[0].CountryCode != "QAT" {
		t.Errorf("Qatar 2022 hosts = %+v, want QAT", got[1].Hosts)
	}
}
