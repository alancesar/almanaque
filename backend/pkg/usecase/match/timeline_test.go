package match

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"almanaque/internal/testdb"

	"almanaque/internal/database"
	"almanaque/internal/fifa"
	"almanaque/pkg/football"
)

const (
	matchTimelineFixtureID = 400128145
)

var (
	// matchTimelineFixturePlayerIDs are every taker, goalkeeper, scorer and
	// assister timeline_final_2022.json's penalties and assists reference.
	matchTimelineFixturePlayerIDs = []uint{
		229397, 266800, 297105, 308300, 332847, 389867, 392905, 401460, 402926, 403109, 405893, 430628, 430696,
	}
)

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestFetchMatchTimeline_Execute(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	srv := newMatchTimelineStub(t)
	db := testdb.Open(t)

	client := fifa.NewClient(srv.URL, nil)
	repository := database.NewPostgres(db)

	// Real FK constraints mean the match, its competition/season/stage/teams
	// and every player the fixture references must already exist. In
	// production FetchMatches saves the match before publishing the
	// match-saved event this usecase runs on.
	testdb.Exec(t, db, `INSERT INTO country (country_code, name) VALUES ('ARG', 'Argentina')`)
	testdb.Exec(t, db, `INSERT INTO confederation (confederation_code, name, country_code) VALUES ('CONMEBOL', 'CONMEBOL', 'ARG')`)
	testdb.Exec(t, db, `INSERT INTO stadium (stadium_id, name) VALUES (0, 'Test Stadium')`)
	testdb.Exec(t, db, `INSERT INTO competition (competition_id, name) VALUES (17, 'FIFA World Cup')`)
	testdb.Exec(t, db, `INSERT INTO season (season_id, competition_id, name) VALUES (255711, 17, 'Qatar 2022')`)
	testdb.Exec(t, db, `INSERT INTO stage (stage_id, season_id, competition_id, name) VALUES (285077, 255711, 17, 'Final')`)
	testdb.Exec(t, db, `INSERT INTO team (team_id, country_code, confederation_code, name) VALUES (43922, 'ARG', 'CONMEBOL', 'Argentina')`)
	testdb.Exec(t, db, `INSERT INTO team (team_id, country_code, confederation_code, name) VALUES (43946, 'ARG', 'CONMEBOL', 'France')`)
	for _, playerID := range matchTimelineFixturePlayerIDs {
		testdb.Exec(t, db, `INSERT INTO player (player_id, name) VALUES ($1, 'Player')`, playerID)
	}

	match := football.Match{
		MatchKey: football.MatchKey{
			MatchID:       matchTimelineFixtureID,
			CompetitionID: 17,
			SeasonID:      255711,
			StageID:       285077,
		},
		HomeTeam: football.MatchTeam{TeamID: 43922},
		AwayTeam: football.MatchTeam{TeamID: 43946},
	}
	if err := repository.SaveMatch(context.Background(), match); err != nil {
		t.Fatal(err)
	}

	uc := NewFetchMatchTimeline(client, repository)
	if err := uc.Execute(context.Background(), matchTimelineFixtureID); err != nil {
		t.Fatal(err)
	}

	testdb.AssertCount(t, db, "match_penalty", 11)
	testdb.AssertCount(t, db, "match_assist", 2)

	// The shootout reads back in kick order, misses included.
	var shootout []string
	if err := db.Select(&shootout, `
		SELECT outcome FROM match_penalty
		WHERE match_id = $1 AND period = 'PenaltyShootout'
		ORDER BY sequence`, matchTimelineFixtureID); err != nil {
		t.Fatal(err)
	}

	want := []string{"Scored", "Scored", "Saved", "Scored", "OffTarget", "Scored", "Scored", "Scored"}
	if len(shootout) != len(want) {
		t.Fatalf("shootout = %v, want %v", shootout, want)
	}

	for i := range want {
		if shootout[i] != want[i] {
			t.Errorf("shootout[%d] = %q, want %q", i, shootout[i], want[i])
		}
	}

	// Saving is an upsert, so running again leaves the same rows.
	if err := uc.Execute(context.Background(), matchTimelineFixtureID); err != nil {
		t.Fatal(err)
	}

	testdb.AssertCount(t, db, "match_penalty", 11)
	testdb.AssertCount(t, db, "match_assist", 2)
}

func newMatchTimelineStub(t *testing.T) *httptest.Server {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/timelines/400128145" {
			t.Errorf("unexpected request: %s", r.URL.Path)
			http.NotFound(w, r)
			return
		}

		body, err := os.ReadFile(filepath.Join("testdata", "timeline_final_2022.json"))
		if err != nil {
			t.Errorf("read fixture: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)

	return srv
}
