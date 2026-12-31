package admin

import (
	"errors"
	"slices"
	"testing"

	"almanaque/internal/testdb"

	"almanaque/internal/database"
	"almanaque/pkg/apperr"
	"almanaque/pkg/football"
	"almanaque/pkg/job"
)

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestPlayerPhotos_RecordsAttempts(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	repository := newPlayerPhotosRepository(t)

	savePhotoURL(t, repository, 1, "a", 1)
	assertPhoto(t, repository, job.PlayerPhoto{PlayerID: 1, Name: "Pelé", URL: "a"})

	for _, attempt := range []struct {
		url, failure string
		want         job.PlayerPhoto
	}{
		{"a", "404", job.PlayerPhoto{PlayerID: 1, Name: "Pelé", URL: "a", Error: "404"}},
		{"a", "", job.PlayerPhoto{PlayerID: 1, Name: "Pelé", URL: "a", Downloaded: true}},
		{"old", "404", job.PlayerPhoto{PlayerID: 1, Name: "Pelé", URL: "a", Downloaded: true}},
	} {
		if err := repository.RecordPlayerPhotoAttempt(t.Context(), 1, attempt.url, attempt.failure); err != nil {
			t.Fatal(err)
		}

		assertPhoto(t, repository, attempt.want)
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestPlayerPhotos_SavesSources(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	repository := newPlayerPhotosRepository(t)

	savePhotoURL(t, repository, 1, "a", 1)
	savePhotoURL(t, repository, 2, "b", 1)
	savePhotoURL(t, repository, 3, "c", 0) // no player_metadata to keep it in

	if err := repository.RecordPlayerPhotoAttempt(t.Context(), 1, "a", ""); err != nil {
		t.Fatal(err)
	}

	savePhotoURL(t, repository, 1, "a", 1)
	assertPhoto(t, repository, job.PlayerPhoto{PlayerID: 1, Name: "Pelé", URL: "a", Downloaded: true})

	// The stored file is of the photo before: it has to be downloaded again.
	savePhotoURL(t, repository, 1, "new", 1)
	assertPhoto(t, repository, job.PlayerPhoto{PlayerID: 1, Name: "Pelé", URL: "new"})

	savePhotoURL(t, repository, 1, "", 1)
	assertPhoto(t, repository, job.PlayerPhoto{PlayerID: 1, Name: "Pelé"})

	assertPhoto(t, repository, job.PlayerPhoto{PlayerID: 2, Name: "Zico", URL: "b"})
	assertPhoto(t, repository, job.PlayerPhoto{PlayerID: 3, Name: "BIRO-BIRO"})
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestPlayerPhotos_OneRunAtATime(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	ctx := t.Context()
	repository := testdb.NewIngestionRepository(t)

	if _, err := repository.GetLastPlayerPhotosRun(ctx); !errors.Is(err, apperr.ErrRecordNotFound) {
		t.Errorf("last run err = %v, want not found", err)
	}

	run, err := repository.CreatePlayerPhotosRun(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := repository.CreatePlayerPhotosRun(ctx); !errors.Is(err, apperr.ErrConflict) {
		t.Errorf("second run err = %v, want a conflict", err)
	}

	want := job.PlayerPhotosResult{Downloaded: 2, Failed: 1, RateLimited: true}
	if err := repository.FinishPlayerPhotosRun(ctx, run.RunID, want, ""); err != nil {
		t.Fatal(err)
	}

	last, err := repository.GetLastPlayerPhotosRun(ctx)
	if err != nil || last.JobType != job.PlayerPhotosJob || last.Status != job.Succeeded || last.PlayerPhotos == nil || *last.PlayerPhotos != want {
		t.Errorf("last run = %+v, %v", last, err)
	}
}

func newPlayerPhotosRepository(t *testing.T) *database.Postgres {
	t.Helper()

	db := testdb.Open(t)
	repository := database.NewPostgres(db)

	if err := repository.SavePlayers(t.Context(), []football.Player{
		{PlayerID: 1, Name: "PELE"}, {PlayerID: 2, Name: "ZICO"}, {PlayerID: 3, Name: "BIRO-BIRO"},
	}); err != nil {
		t.Fatal(err)
	}

	testdb.Exec(t, db, `INSERT INTO player_metadata (player_id, name) VALUES (1, 'Pelé'), (2, 'Zico')`)

	return repository
}

func savePhotoURL(t *testing.T, repository *database.Postgres, playerID uint, url string, want uint) {
	t.Helper()

	source := job.PlayerPhotoSource{PlayerID: playerID, URL: url}
	if url != "" {
		source.Credit = football.PhotoCredit{SourceURL: "https://commons.wikimedia.org/wiki/File:A.jpg", License: "CC0"}
	}

	if got, err := repository.SavePlayerPhotoSources(t.Context(), []job.PlayerPhotoSource{source}); err != nil || got != want {
		t.Fatalf("saved %q = %d, %v, want %d", url, got, err, want)
	}
}

// assertPhoto checks the state of a player's photo, and that the profile has its
// credit only once it was downloaded.
func assertPhoto(t *testing.T, repository *database.Postgres, want job.PlayerPhoto) {
	t.Helper()

	photos, err := repository.ListPlayerPhotos(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	if !slices.Contains(photos, want) {
		t.Errorf("photos = %+v, want %+v in them", photos, want)
	}

	profile, err := repository.GetPlayerProfile(t.Context(), want.PlayerID)
	if err != nil {
		t.Fatal(err)
	}

	if credited := profile.PhotoCredit != nil; credited != want.Downloaded {
		t.Errorf("player %d credited = %v, want %v", want.PlayerID, credited, want.Downloaded)
	}
}
