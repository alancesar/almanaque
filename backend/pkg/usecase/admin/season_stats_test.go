package admin

import (
	"context"
	"errors"
	"testing"

	"almanaque/internal/testdb"

	"almanaque/internal/database"
	"almanaque/pkg/apperr"
	"almanaque/pkg/event"
	"almanaque/pkg/football"
	"almanaque/pkg/job"
)

type (
	fakeRunRecorder struct {
		seasons   []uint
		active    map[uint]bool
		created   []job.Run
		finished  map[uint]string
		createErr error
	}

	fakeRecomputePublisher struct {
		runs []uint
		err  error
	}

	fakeRunStore struct {
		previous job.Status
		started  []uint
		finished map[uint]string
		results  map[uint]job.SeasonRecompute
		missing  bool
		failSave error
	}
)

func (f *fakeRunRecorder) GetSeasonByID(_ context.Context, seasonID uint) (football.Season, error) {
	for _, id := range f.seasons {
		if id == seasonID {
			return football.Season{SeasonID: id}, nil
		}
	}

	return football.Season{}, apperr.ErrRecordNotFound
}

func (f *fakeRunRecorder) ListSeasonIDs(context.Context) ([]uint, error) {
	return f.seasons, nil
}

func (f *fakeRunRecorder) CreateSeasonStatsRun(_ context.Context, seasonID uint, force bool) (job.Run, error) {
	if f.createErr != nil {
		return job.Run{}, f.createErr
	}

	if f.active[seasonID] {
		return job.Run{}, apperr.ErrConflict
	}

	run := job.Run{RunID: uint(len(f.created) + 1), SeasonID: seasonID, Force: force}
	f.created = append(f.created, run)

	return run, nil
}

func (f *fakeRunRecorder) FinishSeasonStatsRun(_ context.Context, runID uint, _ job.SeasonRecompute, failure string) error {
	if f.finished == nil {
		f.finished = map[uint]string{}
	}

	f.finished[runID] = failure

	return nil
}

func (f *fakeRecomputePublisher) PublishSeasonStatsRecomputeRequested(_ context.Context, runID, _ uint, _ bool) error {
	if f.err != nil {
		return f.err
	}

	f.runs = append(f.runs, runID)

	return nil
}

func (f *fakeRunStore) GetSeasonByID(context.Context, uint) (football.Season, error) {
	return football.Season{}, nil
}

func (f *fakeRunStore) ListSeasonIDs(context.Context) ([]uint, error) {
	return nil, nil
}

func (f *fakeRunStore) RecomputeSeasonStats(_ context.Context, seasonID uint, _ bool) (job.SeasonRecompute, error) {
	if f.failSave != nil {
		return job.SeasonRecompute{}, f.failSave
	}

	return job.SeasonRecompute{SeasonID: seasonID, StatsWritten: true, ScorersWritten: 4}, nil
}

func (f *fakeRunStore) StartJobRun(_ context.Context, runID uint) (job.Status, error) {
	if f.missing {
		return job.Queued, apperr.ErrRecordNotFound
	}

	f.started = append(f.started, runID)

	return f.previous, nil
}

func (f *fakeRunStore) FinishSeasonStatsRun(_ context.Context, runID uint, result job.SeasonRecompute, failure string) error {
	if f.finished == nil {
		f.finished = map[uint]string{}
		f.results = map[uint]job.SeasonRecompute{}
	}

	f.finished[runID] = failure
	f.results[runID] = result

	return nil
}

func TestRequestSeasonStatsRecompute_Execute(t *testing.T) {
	t.Parallel()

	t.Run("records the run and publishes the command", func(t *testing.T) {
		t.Parallel()

		recorder := &fakeRunRecorder{seasons: []uint{285023}}
		publisher := &fakeRecomputePublisher{}

		run, err := NewRequestSeasonStatsRecompute(recorder, publisher).Execute(t.Context(), 285023, true)
		if err != nil {
			t.Fatal(err)
		}

		if run.RunID != 1 || run.SeasonID != 285023 || !run.Force {
			t.Errorf("run = %+v, want run 1 of season 285023 forced", run)
		}

		if len(publisher.runs) != 1 || publisher.runs[0] != 1 {
			t.Errorf("published runs = %v, want [1]", publisher.runs)
		}
	})

	t.Run("unknown season is not found and records nothing", func(t *testing.T) {
		t.Parallel()

		recorder := &fakeRunRecorder{seasons: []uint{285023}}
		publisher := &fakeRecomputePublisher{}

		_, err := NewRequestSeasonStatsRecompute(recorder, publisher).Execute(t.Context(), 1, false)
		if !errors.Is(err, apperr.ErrRecordNotFound) {
			t.Fatalf("err = %v, want ErrRecordNotFound", err)
		}

		if len(recorder.created) != 0 || len(publisher.runs) != 0 {
			t.Errorf("created %d runs and published %d, want none", len(recorder.created), len(publisher.runs))
		}
	})

	t.Run("active run is a conflict and publishes nothing", func(t *testing.T) {
		t.Parallel()

		recorder := &fakeRunRecorder{seasons: []uint{285023}, active: map[uint]bool{285023: true}}
		publisher := &fakeRecomputePublisher{}

		_, err := NewRequestSeasonStatsRecompute(recorder, publisher).Execute(t.Context(), 285023, false)
		if !errors.Is(err, apperr.ErrConflict) {
			t.Fatalf("err = %v, want ErrConflict", err)
		}

		if len(publisher.runs) != 0 {
			t.Errorf("published runs = %v, want none", publisher.runs)
		}
	})

	t.Run("publish failure closes the run as failed", func(t *testing.T) {
		t.Parallel()

		wantErr := errors.New("broker down")
		recorder := &fakeRunRecorder{seasons: []uint{285023}}

		_, err := NewRequestSeasonStatsRecompute(recorder, &fakeRecomputePublisher{err: wantErr}).Execute(t.Context(), 285023, false)
		if !errors.Is(err, wantErr) {
			t.Fatalf("err = %v, want %v", err, wantErr)
		}

		if recorder.finished[1] == "" {
			t.Errorf("finished = %v, want run 1 marked failed", recorder.finished)
		}
	})
}

func TestRequestAllSeasonStatsRecompute_Execute(t *testing.T) {
	t.Parallel()

	recorder := &fakeRunRecorder{seasons: []uint{1, 2, 3}, active: map[uint]bool{2: true}}
	publisher := &fakeRecomputePublisher{}
	one := NewRequestSeasonStatsRecompute(recorder, publisher)

	got, err := NewRequestAllSeasonStatsRecompute(one, recorder).Execute(t.Context(), false)
	if err != nil {
		t.Fatal(err)
	}

	if got.Queued != 2 || got.Skipped != 1 {
		t.Errorf("request = %+v, want {Queued:2 Skipped:1}", got)
	}

	if len(publisher.runs) != 2 {
		t.Errorf("published %d commands, want 2", len(publisher.runs))
	}
}

func TestRunSeasonStatsRecompute_Execute(t *testing.T) {
	t.Parallel()

	run := event.SeasonStatsRecomputeRun{RunID: 5, SeasonID: 285023}

	t.Run("recomputes and records what was written", func(t *testing.T) {
		t.Parallel()

		store := &fakeRunStore{}
		if err := NewRunSeasonStatsRecompute(store).Execute(t.Context(), run); err != nil {
			t.Fatal(err)
		}

		if failure, ok := store.finished[5]; !ok || failure != "" {
			t.Fatalf("finished = %v, want run 5 succeeded", store.finished)
		}

		if got := store.results[5]; !got.StatsWritten || got.ScorersWritten != 4 {
			t.Errorf("result = %+v, want stats and 4 scorers written", got)
		}
	})

	t.Run("a run already succeeded is not recomputed again", func(t *testing.T) {
		t.Parallel()

		store := &fakeRunStore{previous: job.Succeeded}
		if err := NewRunSeasonStatsRecompute(store).Execute(t.Context(), run); err != nil {
			t.Fatal(err)
		}

		if len(store.finished) != 0 {
			t.Errorf("finished = %v, want none", store.finished)
		}
	})

	t.Run("failure is recorded and returned for the retry", func(t *testing.T) {
		t.Parallel()

		wantErr := errors.New("db down")
		store := &fakeRunStore{failSave: wantErr}

		if err := NewRunSeasonStatsRecompute(store).Execute(t.Context(), run); !errors.Is(err, wantErr) {
			t.Fatalf("err = %v, want %v", err, wantErr)
		}

		if store.finished[5] != "db down" {
			t.Errorf("finished = %v, want run 5 failed with db down", store.finished)
		}
	})

	t.Run("unknown run fails without recomputing", func(t *testing.T) {
		t.Parallel()

		store := &fakeRunStore{missing: true}
		if err := NewRunSeasonStatsRecompute(store).Execute(t.Context(), run); !errors.Is(err, apperr.ErrRecordNotFound) {
			t.Fatalf("err = %v, want ErrRecordNotFound", err)
		}
	})
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestSeasonStatsAdmin_RunLifecycle(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	ctx := context.Background()
	db := testdb.Open(t)
	repository := database.NewPostgres(db)
	testdb.SeedRecomputeSeason(t, db)

	// FIFA's running-season shape (matches_played = 0) counts as empty until real
	// data arrives or a recompute fills it in.
	if err := repository.SaveSeasonStats(ctx, football.SeasonStats{SeasonID: testdb.RecomputeSeasonID, AvgTotalAttempts: 12.5}); err != nil {
		t.Fatal(err)
	}

	statuses := listStatuses(t, repository)
	if statuses[0].LastRun != nil {
		t.Fatalf("last run = %+v, want nil", statuses[0].LastRun)
	}
	assertStatsStatus(t, statuses[0], job.StatsNone, 0, 2)

	run, err := repository.CreateSeasonStatsRun(ctx, testdb.RecomputeSeasonID, false)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := repository.CreateSeasonStatsRun(ctx, testdb.RecomputeSeasonID, true); !errors.Is(err, apperr.ErrConflict) {
		t.Fatalf("overlapping run err = %v, want ErrConflict", err)
	}

	runner := NewRunSeasonStatsRecompute(repository)
	command := event.SeasonStatsRecomputeRun{RunID: run.RunID, SeasonID: testdb.RecomputeSeasonID}

	if err := runner.Execute(ctx, command); err != nil {
		t.Fatal(err)
	}

	status := listStatuses(t, repository)[0]
	assertSucceeded(t, status.LastRun)
	assertStatsStatus(t, status, job.StatsDerived, 2, 2)

	if status.ScorersDerived == 0 {
		t.Errorf("status = %+v, want derived scorers", status)
	}

	// A new played match makes derived stats lag behind played_matches.
	testdb.Exec(t, db, `UPDATE match SET match_status = 'Played' WHERE match_id = 3`)
	assertStatsStatus(t, listStatuses(t, repository)[0], job.StatsDerived, 2, 3)

	// Real FIFA statistics (matches_played > 0) report StatsFIFA.
	if err := repository.SaveSeasonStats(ctx, football.SeasonStats{
		SeasonID: testdb.RecomputeSeasonID, MatchesPlayed: 64, GoalsScored: 172,
	}); err != nil {
		t.Fatal(err)
	}

	assertStatsStatus(t, listStatuses(t, repository)[0], job.StatsFIFA, 64, 3)

	// A redelivered command leaves the finished run alone.
	if err := runner.Execute(ctx, command); err != nil {
		t.Fatal(err)
	}

	assertSucceeded(t, listStatuses(t, repository)[0].LastRun)

	// With the run finished the season accepts a new one.
	if _, err := repository.CreateSeasonStatsRun(ctx, testdb.RecomputeSeasonID, true); err != nil {
		t.Errorf("run after the previous finished: %v", err)
	}

	unknown := event.SeasonStatsRecomputeRun{RunID: 999999, SeasonID: testdb.RecomputeSeasonID}
	if err := runner.Execute(ctx, unknown); !errors.Is(err, apperr.ErrRecordNotFound) {
		t.Errorf("unknown run err = %v, want ErrRecordNotFound", err)
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestSeasonStatsAdmin_UpcomingSeasonHasNoPlayedMatches(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	db := testdb.Open(t)
	testdb.Exec(t, db, `INSERT INTO competition (competition_id, name) VALUES (17, 'FIFA World Cup')`)
	testdb.Exec(t, db, `INSERT INTO season (season_id, competition_id, name) VALUES (285099, 17, 'Upcoming 2027')`)

	statuses := listStatuses(t, database.NewPostgres(db))
	assertStatsStatus(t, statuses[0], job.StatsNone, 0, 0)
}

func listStatuses(t *testing.T, repository *database.Postgres) []job.SeasonStatsStatus {
	t.Helper()

	statuses, err := repository.ListSeasonStatsStatus(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	if len(statuses) != 1 {
		t.Fatalf("statuses = %+v, want one season", statuses)
	}

	return statuses
}

func assertSucceeded(t *testing.T, last *job.Run) {
	t.Helper()

	if last == nil || last.Status != job.Succeeded || last.Recompute == nil || !last.Recompute.StatsWritten ||
		last.StartedAt.IsZero() || last.FinishedAt.IsZero() {
		t.Fatalf("last run = %+v, want a succeeded run with its result", last)
	}
}

func assertStatsStatus(t *testing.T, got job.SeasonStatsStatus, source job.StatsSource, statsMatches, played uint) {
	t.Helper()

	if got.StatsSource != source || got.StatsMatchesPlayed != statsMatches || got.PlayedMatches != played {
		t.Fatalf("status = %+v, want source=%s stats_matches_played=%d played_matches=%d",
			got, source, statsMatches, played)
	}
}
