package usecase

import (
	"context"
	"errors"
	"testing"

	"fifa-dataset/internal/database"
	"fifa-dataset/pkg/football"

	"github.com/jmoiron/sqlx"
)

const (
	ingestedCompetitionID = 17
	stepsSeasons          = 2
)

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestIngestionRun_Lifecycle(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	ctx := context.Background()
	repository := newIngestionRepository(t)
	total := stepsSeasons * uint(len(football.IngestionSteps()))

	run := startIngestionRun(t, repository)

	// Seeding twice leaves the steps as they are.
	for range 2 {
		if err := repository.SeedIngestionSteps(ctx, run.RunID, []uint{1, 2}); err != nil {
			t.Fatal(err)
		}
	}

	// The backfill returning does not end a run whose steps are pending.
	if err := repository.SettleIngestionRun(ctx, run.RunID); err != nil {
		t.Fatal(err)
	}

	assertRunStatus(t, repository, football.JobRunning, total)

	runSteps(t, repository, run.RunID)

	// Every step finished and one failed: the run failed, with the progress per season.
	last := assertRunStatus(t, repository, football.JobFailed, total)
	assertSquadsFailed(t, last)

	// A redelivered event that finally succeeds recovers the run.
	if err := repository.MarkStepDone(ctx, run.RunID, 2, football.StepSquads); err != nil {
		t.Fatal(err)
	}

	assertRunStatus(t, repository, football.JobSucceeded, total)
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestIngestionRun_OneActiveRunPerCompetition(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	ctx := context.Background()
	repository := newIngestionRepository(t)

	run := startIngestionRun(t, repository)

	if _, err := repository.CreateIngestionRun(ctx, ingestedCompetitionID); !errors.Is(err, football.ErrConflict) {
		t.Fatalf("overlapping run err = %v, want ErrConflict", err)
	}

	if _, err := repository.CreateIngestionRun(ctx, 18); err != nil {
		t.Errorf("another competition's run: %v", err)
	}

	if err := repository.FinishIngestionRun(ctx, run.RunID, "boom"); err != nil {
		t.Fatal(err)
	}

	// With the run finished the competition accepts a new one, and a listing
	// shows only the latest.
	next, err := repository.CreateIngestionRun(ctx, ingestedCompetitionID)
	if err != nil {
		t.Fatalf("run after the previous finished: %v", err)
	}

	runs, err := repository.ListLastIngestionRuns(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if runs[ingestedCompetitionID].RunID != next.RunID || len(runs) != 2 {
		t.Errorf("listed %d competitions with run %d, want 2 with run %d", len(runs), runs[ingestedCompetitionID].RunID, next.RunID)
	}

	if _, err := repository.GetLastIngestionRun(ctx, 999); !errors.Is(err, football.ErrRecordNotFound) {
		t.Errorf("unknown competition err = %v, want ErrRecordNotFound", err)
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestIngestionRun_NoSeasonsSucceedsOnSettle(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	repository := newIngestionRepository(t)
	run := startIngestionRun(t, repository)

	if err := repository.SettleIngestionRun(context.Background(), run.RunID); err != nil {
		t.Fatal(err)
	}

	assertRunStatus(t, repository, football.JobSucceeded, 0)
}

// newIngestionRepository returns a repository over a clean fifa_test, with the
// ingestion runs of a previous test removed (they have no season to cascade from).
func newIngestionRepository(t *testing.T) *database.Postgres {
	t.Helper()

	db := newBackfillDB(t)
	mustExecIngestion(t, db, "DELETE FROM admin_job_run")

	return database.NewPostgres(db)
}

func mustExecIngestion(t *testing.T, db *sqlx.DB, query string) {
	t.Helper()

	if _, err := db.ExecContext(context.Background(), query); err != nil {
		t.Fatal(err)
	}
}

// startIngestionRun records an ingestion run of the competition and starts it.
func startIngestionRun(t *testing.T, repository *database.Postgres) football.JobRun {
	t.Helper()

	ctx := context.Background()

	run, err := repository.CreateIngestionRun(ctx, ingestedCompetitionID)
	if err != nil {
		t.Fatal(err)
	}

	if run.JobType != football.IngestionJob || run.CompetitionID != ingestedCompetitionID || run.Status != football.JobQueued {
		t.Fatalf("run = %+v, want a queued ingestion of competition %d", run, ingestedCompetitionID)
	}

	if _, err := repository.StartJobRun(ctx, run.RunID); err != nil {
		t.Fatal(err)
	}

	return run
}

// runSteps walks every step of seasons 1 and 2 through its attempts: all end
// done except the squads of season 2, which fails after its retries.
func runSteps(t *testing.T, repository *database.Postgres, runID uint) {
	t.Helper()

	ctx := context.Background()

	for _, season := range []uint{1, 2} {
		for _, step := range football.IngestionSteps() {
			if err := repository.MarkStepRunning(ctx, runID, season, step); err != nil {
				t.Fatal(err)
			}

			if err := repository.RecordStepError(ctx, runID, season, step, "attempt failed"); err != nil {
				t.Fatal(err)
			}

			var err error
			if season == 2 && step == football.StepSquads {
				err = repository.MarkStepFailed(ctx, runID, season, step, "retries exhausted")
			} else {
				err = repository.MarkStepDone(ctx, runID, season, step)
			}

			if err != nil {
				t.Fatal(err)
			}
		}
	}
}

func assertSquadsFailed(t *testing.T, run football.IngestionRun) {
	t.Helper()

	for _, season := range run.Seasons {
		if season.SeasonID != 2 {
			continue
		}

		if season.StepsFailed != 1 || season.StepsDone != uint(len(football.IngestionSteps()))-1 {
			t.Errorf("season 2 = %+v, want one failed and the rest done", season)
		}

		for _, step := range season.Steps {
			if step.Step == football.StepSquads && (step.Status != football.StepFailed || step.Error != "retries exhausted") {
				t.Errorf("squads = %+v, want failed with its reason", step)
			}
		}

		return
	}

	t.Error("season 2 is missing from the run")
}

func assertRunStatus(t *testing.T, repository *database.Postgres, want football.JobStatus, wantSteps uint) football.IngestionRun {
	t.Helper()

	run, err := repository.GetLastIngestionRun(context.Background(), ingestedCompetitionID)
	if err != nil {
		t.Fatal(err)
	}

	var steps uint
	for _, season := range run.Seasons {
		steps += season.StepsTotal
	}

	if run.Status != want || steps != wantSteps {
		t.Fatalf("run = %v with %d steps, want %v with %d", run.Status, steps, want, wantSteps)
	}

	return run
}
