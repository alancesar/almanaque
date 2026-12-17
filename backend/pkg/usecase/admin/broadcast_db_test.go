package admin

import (
	"context"
	"errors"
	"testing"

	"almanaque/internal/database"
	"almanaque/internal/testdb"
	"almanaque/pkg/apperr"
	"almanaque/pkg/job"
)

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestBroadcastsRun_OneActivePerSeason(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	ctx := context.Background()
	db := testdb.Open(t)
	testdb.SeedRecomputeSeason(t, db)

	repository := database.NewPostgres(db)

	if _, err := repository.GetLastBroadcastsRun(ctx, testdb.RecomputeSeasonID); !errors.Is(err, apperr.ErrRecordNotFound) {
		t.Fatalf("last run before any = %v, want ErrRecordNotFound", err)
	}

	run, err := repository.CreateBroadcastsRun(ctx, testdb.RecomputeSeasonID)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := repository.CreateBroadcastsRun(ctx, testdb.RecomputeSeasonID); !errors.Is(err, apperr.ErrConflict) {
		t.Fatalf("second run while one is queued: err = %v, want ErrConflict", err)
	}

	result := job.BroadcastsResult{Countries: 1, Matches: 3, Channels: 9}
	if err := repository.FinishBroadcastsRun(ctx, run.RunID, result, ""); err != nil {
		t.Fatal(err)
	}

	last, err := NewListSeasonBroadcasts(repository).Execute(ctx, testdb.RecomputeSeasonID)
	if err != nil {
		t.Fatal(err)
	}

	if last.LastRun == nil || last.LastRun.Status != job.Succeeded || last.LastRun.Broadcasts == nil || *last.LastRun.Broadcasts != result {
		t.Fatalf("last run = %+v, want succeeded with %+v", last.LastRun, result)
	}

	// Finished, so a new one is allowed.
	if _, err := repository.CreateBroadcastsRun(ctx, testdb.RecomputeSeasonID); err != nil {
		t.Errorf("run after the previous finished: %v", err)
	}
}
