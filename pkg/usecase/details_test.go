package usecase

import (
	"context"
	"fifa-dataset/internal/database"
	"fifa-dataset/internal/database/model"
	"fifa-dataset/internal/fifa"
	"fifa-dataset/pkg/football"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

const matchDetailsFixtureID = 400128131

func newMatchDetailsStub(t *testing.T) *httptest.Server {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/live/football/400128131" {
			t.Errorf("unexpected request: %s", r.URL.Path)
			http.NotFound(w, r)
			return
		}

		body, err := os.ReadFile(filepath.Join("testdata", "details.json"))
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

func TestFetchMatchDetails_Execute(t *testing.T) {
	srv := newMatchDetailsStub(t)
	db := newBackfillDB(t)

	client := fifa.NewClient(srv.URL)
	repository, err := database.NewGorm(db)
	if err != nil {
		t.Fatal(err)
	}

	// GetMatchDetails looks up the Match row first, so one must already
	// exist before Execute can fetch and save its details.
	match := football.Match{
		MatchKey: football.MatchKey{
			MatchID:       matchDetailsFixtureID,
			CompetitionID: 17,
			SeasonID:      255711,
			StageID:       285073,
		},
		HomeTeam: football.MatchTeam{Team: football.Team{TeamID: 43922}},
		AwayTeam: football.MatchTeam{Team: football.Team{TeamID: 43976}},
	}
	if err := repository.SaveMatch(context.Background(), match); err != nil {
		t.Fatal(err)
	}

	uc := NewFetchMatchDetails(client, repository)
	if err := uc.Execute(context.Background(), matchDetailsFixtureID); err != nil {
		t.Fatal(err)
	}

	assertCount(t, db, &model.MatchPlayer{}, 4)
	assertCount(t, db, &model.MatchGoal{}, 3)
	assertCount(t, db, &model.MatchBooking{}, 2)
	assertCount(t, db, &model.MatchSubstitution{}, 2)

	// Details are already saved, so a second Execute must be a no-op rather
	// than re-fetching and re-saving (or erroring).
	if err := uc.Execute(context.Background(), matchDetailsFixtureID); err != nil {
		t.Fatal(err)
	}

	assertCount(t, db, &model.MatchPlayer{}, 4)
	assertCount(t, db, &model.MatchGoal{}, 3)
	assertCount(t, db, &model.MatchBooking{}, 2)
	assertCount(t, db, &model.MatchSubstitution{}, 2)
}
