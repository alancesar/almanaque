package usecase

import (
	"bytes"
	"context"
	"fifa-dataset/internal/database"
	"fifa-dataset/internal/database/model"
	"fifa-dataset/internal/fifa"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

const (
	fifaWorldCupCompetitionID = 17

	cityFixtureID = "400256355"
	teamFixtureID = "1884426"
)

// serveFixture reads path once and writes its bytes verbatim on every
// request.
func serveFixture(t *testing.T, path string) http.HandlerFunc {
	t.Helper()

	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}
}

// serveFixtureWithID is serveFixture, but replaces every occurrence of
// placeholder with the request URL's trailing path segment. city.json and
// team.json are single fixed-ID fixtures; without this substitution, every
// distinct city/team ID requested during backfill would decode to the same
// row and collapse via upsert, making the resulting counts meaningless.
func serveFixtureWithID(t *testing.T, path, placeholder string) http.HandlerFunc {
	t.Helper()

	tmpl, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	return func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]
		body := bytes.ReplaceAll(tmpl, []byte(placeholder), []byte(id))

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}
}

func newBackfillStub(t *testing.T) *httptest.Server {
	t.Helper()

	fixture := func(name string) string {
		return filepath.Join("testdata", name)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/countries", serveFixture(t, fixture("countries.json")))
	mux.HandleFunc("/confederations", serveFixture(t, fixture("confederations.json")))
	mux.HandleFunc("/competitions/17", serveFixture(t, fixture("competition.json")))
	mux.HandleFunc("/competitionstatistics/competition/17", serveFixture(t, fixture("stats.json")))
	mux.HandleFunc("/seasons/285023", serveFixture(t, fixture("season.json")))
	mux.HandleFunc("/stages", serveFixture(t, fixture("stages.json")))
	mux.HandleFunc("/competitiongroups", serveFixture(t, fixture("groups.json")))
	mux.HandleFunc("/stadiums/season/285023", serveFixture(t, fixture("stadiums.json")))
	mux.HandleFunc("/teams/squads/all/17/285023", serveFixture(t, fixture("squads.json")))
	mux.HandleFunc("/calendar/matches", serveFixture(t, fixture("matches.json")))
	mux.HandleFunc("/cities/id/", serveFixtureWithID(t, fixture("city.json"), cityFixtureID))
	mux.HandleFunc("/teams/", serveFixtureWithID(t, fixture("team.json"), teamFixtureID))

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	return srv
}

func newBackfillDB(t *testing.T) *gorm.DB {
	t.Helper()

	dbPath := filepath.Join(t.TempDir(), "backfill.db")

	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}

	if err := db.AutoMigrate(
		&model.Country{},
		&model.Confederation{},
		&model.Competition{},
		&model.Season{},
		&model.Stage{},
		&model.Group{},
		&model.City{},
		&model.Stadium{},
		&model.Team{},
		&model.Player{},
		&model.SquadPlayer{},
		&model.Referee{},
		&model.Match{},
		&model.MatchEvent{},
		&model.MatchDetailsKey{},
		&model.MatchPlayer{},
		&model.MatchGoal{},
		&model.MatchBooking{},
		&model.MatchSubstitution{},
	); err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		sqlDB, err := db.DB()
		if err == nil {
			_ = sqlDB.Close()
		}
		_ = os.Remove(dbPath)
	})

	return db
}

func assertCount(t *testing.T, db *gorm.DB, m any, want int64) {
	t.Helper()

	var got int64
	if err := db.Model(m).Count(&got).Error; err != nil {
		t.Fatal(err)
	}

	if got != want {
		t.Errorf("%T count = %d, want %d", m, got, want)
	}
}

func TestBackfill_Execute(t *testing.T) {
	srv := newBackfillStub(t)
	db := newBackfillDB(t)

	client := fifa.NewClient(srv.URL)
	repository := database.NewGorm(db)
	backfill := NewBackfill(client, repository)

	if err := backfill.Execute(context.Background(), fifaWorldCupCompetitionID); err != nil {
		t.Fatal(err)
	}

	assertCount(t, db, &model.Country{}, 1)
	assertCount(t, db, &model.Confederation{}, 6)
	assertCount(t, db, &model.Competition{}, 1)
	assertCount(t, db, &model.Season{}, 1)
	assertCount(t, db, &model.Stage{}, 7)
	assertCount(t, db, &model.Group{}, 10)
	assertCount(t, db, &model.City{}, 10)
	assertCount(t, db, &model.Stadium{}, 10)
	assertCount(t, db, &model.Team{}, 3)
	assertCount(t, db, &model.Player{}, 30)
	assertCount(t, db, &model.SquadPlayer{}, 30)
	assertCount(t, db, &model.Match{}, 10)

	var competition model.Competition
	if err := db.First(&competition, fifaWorldCupCompetitionID).Error; err != nil {
		t.Fatal(err)
	}
	if competition.Name != "FIFA World Cup™" {
		t.Errorf("competition.Name = %q, want %q", competition.Name, "FIFA World Cup™")
	}

	var match model.Match
	if err := db.First(&match).Error; err != nil {
		t.Fatal(err)
	}
	if match.SeasonID != 285023 {
		t.Errorf("match.SeasonID = %d, want 285023", match.SeasonID)
	}
	if match.HomeTeamID == 0 || match.AwayTeamID == 0 {
		t.Errorf("match has zero-value team IDs: home=%d away=%d", match.HomeTeamID, match.AwayTeamID)
	}
}
