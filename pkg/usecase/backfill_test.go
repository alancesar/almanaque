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

// newBackfillStub serves the fixture matching each request's path. city.json
// and team.json are single fixed-ID fixtures, so their cases also set
// placeholder: without substituting the request's trailing path segment for
// it, every distinct city/team ID requested during backfill would decode to
// the same row and collapse via upsert, making the resulting counts
// meaningless.
func newBackfillStub(t *testing.T) *httptest.Server {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var fixture, placeholder string

		switch {
		case r.URL.Path == "/countries":
			fixture = "countries.json"
		case r.URL.Path == "/confederations":
			fixture = "confederations.json"
		case r.URL.Path == "/competitions/17":
			fixture = "competition.json"
		case r.URL.Path == "/competitionstatistics/competition/17":
			fixture = "stats.json"
		case r.URL.Path == "/seasons/285023":
			fixture = "season.json"
		case r.URL.Path == "/stages":
			fixture = "stages.json"
		case r.URL.Path == "/competitiongroups":
			fixture = "groups.json"
		case r.URL.Path == "/stadiums/season/285023":
			fixture = "stadiums.json"
		case r.URL.Path == "/teams/squads/all/17/285023":
			fixture = "squads.json"
		case r.URL.Path == "/calendar/matches":
			fixture = "matches.json"
		case strings.HasPrefix(r.URL.Path, "/cities/id/"):
			fixture, placeholder = "city.json", cityFixtureID
		case strings.HasPrefix(r.URL.Path, "/teams/"):
			fixture, placeholder = "team.json", teamFixtureID
		default:
			t.Errorf("unexpected request: %s", r.URL.Path)
			http.NotFound(w, r)
			return
		}

		body, err := os.ReadFile(filepath.Join("testdata", fixture))
		if err != nil {
			t.Errorf("read fixture: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if placeholder != "" {
			id := r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]
			body = bytes.ReplaceAll(body, []byte(placeholder), []byte(id))
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}))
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
