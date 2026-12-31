package admin

import (
	"context"
	"errors"
	"testing"

	"almanaque/internal/testdb"

	"almanaque/internal/database"
	"almanaque/pkg/apperr"
	"almanaque/pkg/football"
	"almanaque/pkg/job"

	"github.com/jmoiron/sqlx"
)

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestStadiumPhotos_ListsTheSeasonsStadiums(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	db := newPhotosDB(t)

	got, err := NewListSeasonStadiumPhotos(database.NewPostgres(db), &fakePhotoStore{}).Execute(context.Background(), testdb.RecomputeSeasonID)
	if err != nil {
		t.Fatalf("list: %v", err)
	}

	if len(got.Photos) != 1 || got.Photos[0].StadiumID != 0 || got.Photos[0].PhotoURL == "" || got.Photos[0].Status != job.PhotoMissing {
		t.Fatalf("photos = %+v, want only the season's stadium, missing, with its source", got.Photos)
	}

	if got.LastRun != nil {
		t.Errorf("LastRun = %+v, want none", got.LastRun)
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestStadiumPhotos_RecordsAttempts(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	ctx := context.Background()
	db := newPhotosDB(t)
	repository := database.NewPostgres(db)
	lister := NewListSeasonStadiumPhotos(repository, &fakePhotoStore{})

	if err := repository.RecordStadiumPhotoAttempt(ctx, 0, "response is not an image"); err != nil {
		t.Fatalf("record failure: %v", err)
	}

	got, _ := lister.Execute(ctx, testdb.RecomputeSeasonID)
	if p := got.Photos[0]; p.Status != job.PhotoFailed || p.Attempts != 1 || p.LastError == "" || p.LastAttemptAt.IsZero() {
		t.Fatalf("photo after failure = %+v", p)
	}

	if err := repository.RecordStadiumPhotoAttempt(ctx, 0, ""); err != nil {
		t.Fatalf("record success: %v", err)
	}

	var (
		attempts int
		stored   bool
	)

	if err := db.QueryRowContext(ctx, `SELECT attempts, status = 'stored' AND last_error = '' AND photo_updated_at IS NOT NULL
		FROM stadium_photo WHERE stadium_id = 0`).Scan(&attempts, &stored); err != nil {
		t.Fatal(err)
	}

	if attempts != 2 || !stored {
		t.Errorf("attempts = %d, stored = %v, want 2 and true", attempts, stored)
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestStadiumPhotos_OneRunAtATimeAcrossSeasons(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	ctx := context.Background()
	db := newPhotosDB(t)
	repository := database.NewPostgres(db)
	request := NewRequestStadiumPhotosDownload(repository, &fakePhotoPublisher{})

	testdb.Exec(t, db, `INSERT INTO season (season_id, competition_id, name) VALUES (1, 17, 'Other')`)

	run, err := request.Execute(ctx, testdb.RecomputeSeasonID, 0)
	if err != nil {
		t.Fatalf("first request: %v", err)
	}

	if _, err := request.Execute(ctx, 1, 0); !errors.Is(err, apperr.ErrConflict) {
		t.Fatalf("second request error = %v, want ErrConflict", err)
	}

	if err := repository.FinishStadiumPhotosRun(ctx, run.RunID, job.StadiumPhotosResult{Downloaded: 2, Failed: 1}, ""); err != nil {
		t.Fatalf("finish: %v", err)
	}

	if _, err := request.Execute(ctx, 1, 0); err != nil {
		t.Fatalf("request after the first finished: %v", err)
	}

	last, err := repository.GetLastStadiumPhotosRun(ctx, testdb.RecomputeSeasonID)
	if err != nil {
		t.Fatalf("last run: %v", err)
	}

	if last.Status != job.Succeeded || last.StadiumPhotos == nil || last.StadiumPhotos.Downloaded != 2 || last.StadiumPhotos.Failed != 1 {
		t.Errorf("last run = %+v, want succeeded with 2 downloaded and 1 failed", last)
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestStadiumPhotos_SavesTheStadiums(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	ctx := t.Context()
	db := newPhotosDB(t)
	repository := database.NewPostgres(db)
	stadium := job.StadiumMetadata{
		StadiumID: 0, Capacity: 100, Location: &football.Location{Latitude: 1, Longitude: 2}, PhotoURL: "a",
		Credit: football.PhotoCredit{SourceURL: "page", License: "CC0"},
	}

	for _, step := range []struct {
		url, credited string
		attempt       bool
	}{
		{"a", "", false},
		{"a", "a", true},
		{"a", "a", false}, // the same photo: nothing to download
		{"b", "", false},  // the file is of the one before
		{"b", "b", true},
		{"", "", false},
	} {
		stadium.PhotoURL = step.url
		if err := repository.SaveStadiumMetadata(ctx, []job.StadiumMetadata{stadium}); err != nil {
			t.Fatal(err)
		}

		if step.attempt {
			if err := repository.RecordStadiumPhotoAttempt(ctx, 0, ""); err != nil {
				t.Fatal(err)
			}
		}

		got, err := repository.GetStadiumDetails(ctx, 0)
		if err != nil || got.Capacity != 100 || got.PhotoURL != step.credited || (got.PhotoCredit != nil) != (step.credited != "") {
			t.Errorf("after %+v = %+v, %v", step, got.Stadium, err)
		}

		if has, err := repository.HasStadiumPhoto(ctx, 0); err != nil || has != (step.credited != "") {
			t.Errorf("after %+v has a photo = %v, %v", step, has, err)
		}
	}

	if photos, err := repository.ListStadiumPhotos(ctx); err != nil || len(photos) != 2 {
		t.Errorf("every stadium = %+v, %v, want the 2 stored", photos, err)
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestStadiumPhotos_RunOfEveryStadium(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	repository := database.NewPostgres(newPhotosDB(t))

	run, err := repository.CreateStadiumPhotosRun(t.Context(), 0)
	if err != nil {
		t.Fatal(err)
	}

	if last, err := repository.GetLastStadiumPhotosRun(t.Context(), testdb.RecomputeSeasonID); err != nil || last.RunID != run.RunID || last.SeasonID != 0 {
		t.Errorf("the season's last run = %+v, %v, want the one of every stadium", last, err)
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestPlayerNames_KeepThePhotos(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	repository := newPlayerPhotosRepository(t)
	savePhotoURL(t, repository, 1, "a", 1)

	if err := repository.SavePlayerNames(t.Context(), []job.PlayerNames{{PlayerID: 1, Name: "Edson"}, {PlayerID: 3, Name: "Biro-Biro"}}); err != nil {
		t.Fatal(err)
	}

	assertPhoto(t, repository, job.PlayerPhoto{PlayerID: 1, Name: "Edson", URL: "a"})
	assertPhoto(t, repository, job.PlayerPhoto{PlayerID: 2, Name: "Zico"})
	assertPhoto(t, repository, job.PlayerPhoto{PlayerID: 3, Name: "Biro-Biro"})
}

// newPhotosDB seeds the recompute season, whose matches played at stadium 0,
// gives that stadium a photo source and adds a stadium no match used.
func newPhotosDB(t *testing.T) *sqlx.DB {
	t.Helper()

	db := testdb.Open(t)
	testdb.SeedRecomputeSeason(t, db)

	testdb.Exec(t, db, `INSERT INTO stadium (stadium_id, name) VALUES (1, 'Never used')`)
	testdb.Exec(t, db, `INSERT INTO stadium_metadata (stadium_id, photo_url) VALUES (0, 'https://example.test/0.jpg')
		ON CONFLICT (stadium_id) DO UPDATE SET photo_url = EXCLUDED.photo_url`)

	return db
}
