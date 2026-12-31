package match

import (
	"context"
	"errors"
	"testing"
	"time"

	"almanaque/internal/database"
	"almanaque/internal/testdb"
	"almanaque/pkg/apperr"
	"almanaque/pkg/football"

	"github.com/jmoiron/sqlx"
)

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestGetMatchByID_Stadium(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	const stageID uint = 285063

	db := testdb.Open(t)
	repository := database.NewPostgres(db)
	ctx := context.Background()

	testdb.SeedWorldCup(t, repository)
	testdb.Exec(t, db, `INSERT INTO stage (stage_id, season_id, competition_id, name, start_date, end_date, type, "order", created_at, updated_at)
		VALUES ($1, 255711, 17, 'First Stage', '2022-11-20', '2022-12-02', 'GroupStage', 1, now(), now())`, stageID)
	testdb.Exec(t, db, `INSERT INTO city (city_id, name, country_code, created_at, updated_at) VALUES (7, 'LUSAIL', 'QAT', now(), now())`)
	testdb.Exec(t, db, `INSERT INTO stadium (stadium_id, name, city_id, created_at, updated_at) VALUES
		(1, 'Lusail Stadium', 7, now(), now()),
		(2, 'Cityless Stadium', NULL, now(), now()),
		(3, 'Vanishing Stadium', NULL, now(), now())`)
	testdb.Exec(t, db, `DELETE FROM stadium_metadata WHERE stadium_id = 1`)
	testdb.Exec(t, db, `INSERT INTO stadium_metadata (stadium_id, capacity, photo_url) VALUES (1, 80000, 'https://example.test/1.jpg')`)

	for matchID, stadiumID := range map[uint]uint{1: 1, 2: 2, 3: 3} {
		kickoff := time.Date(2022, 11, 20, 15, 0, 0, 0, time.UTC)

		if err := repository.SaveMatch(ctx, football.Match{
			MatchKey:    football.MatchKey{MatchID: matchID, CompetitionID: 17, SeasonID: 255711, StageID: stageID},
			Date:        kickoff,
			LocalDate:   kickoff,
			HomeTeam:    football.MatchTeam{TeamID: 1},
			AwayTeam:    football.MatchTeam{TeamID: 2},
			MatchNumber: matchID,
			Stadium:     football.Stadium{StadiumID: stadiumID},
		}); err != nil {
			t.Fatal(err)
		}
	}

	got, err := repository.GetMatchByID(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}

	want := football.Stadium{
		StadiumID: 1, Name: "Lusail Stadium", CityID: 7, Capacity: 80000,
		CityName: "LUSAIL", CountryCode: "QAT", CountryName: "Qatar",
	}
	if got.Stadium != want {
		t.Errorf("GetMatchByID stadium = %+v, want %+v", got.Stadium, want)
	}

	got, err = repository.GetMatchByID(ctx, 2)
	if err != nil {
		t.Fatal(err)
	}

	if got.Stadium.Name != "Cityless Stadium" || got.Stadium.CityName != "" || got.Stadium.CountryName != "" {
		t.Errorf("stadium without city = %+v, want the name only", got.Stadium)
	}

	assertAbsentStadium(t, db, repository, 3)

	if _, err := repository.GetMatchByID(ctx, 99); !errors.Is(err, apperr.ErrRecordNotFound) {
		t.Errorf("unknown match error = %v, want ErrRecordNotFound", err)
	}

	entries, err := repository.ListMatches(ctx, football.MatchFilter{SeasonID: 255711})
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 3 || entries[0].Stadium != want || entries[1].Stadium.Name != "Cityless Stadium" {
		t.Errorf("ListMatches stadiums = %+v, want the same enrichment as GetMatchByID", entries)
	}
}

// assertAbsentStadium removes a stadium behind the foreign key's back, so the
// match points at a row that no longer exists, and expects a silent fallback.
func assertAbsentStadium(t *testing.T, db *sqlx.DB, repository *database.Postgres, matchID uint) {
	t.Helper()

	ctx := context.Background()
	testdb.Exec(t, db, `ALTER TABLE match DISABLE TRIGGER ALL`)
	t.Cleanup(func() { enableTriggers(db, "match") })
	testdb.Exec(t, db, `ALTER TABLE stadium DISABLE TRIGGER ALL`)
	t.Cleanup(func() { enableTriggers(db, "stadium") })
	testdb.Exec(t, db, `DELETE FROM stadium WHERE stadium_id = 3`)

	got, err := repository.GetMatchByID(ctx, matchID)
	if err != nil {
		t.Fatalf("GetMatchByID with a missing stadium: %v", err)
	}

	if got.Stadium.StadiumID != 3 || got.Stadium.Name != "" || got.Stadium.CityName != "" {
		t.Errorf("missing stadium = %+v, want only its ID", got.Stadium)
	}
}

// enableTriggers undoes DISABLE TRIGGER ALL; t.Context is already canceled
// when cleanups run, so it uses its own context.
func enableTriggers(db *sqlx.DB, table string) {
	_, _ = db.ExecContext(context.Background(), `ALTER TABLE `+table+` ENABLE TRIGGER ALL`)
}
