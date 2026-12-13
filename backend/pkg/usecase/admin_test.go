package usecase_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"fifa-dataset/pkg/event"
	"fifa-dataset/pkg/football"
	"fifa-dataset/pkg/usecase"
)

type (
	fakeAvailableCompetitionClient struct {
		competitions []football.Competition
		err          error
	}

	fakeCompetitionLister struct {
		summaries []football.CompetitionSummary
		err       error
	}

	fakeIngestionPublisher struct {
		runIDs         []uint
		competitionIDs []uint
		err            error
	}

	fakeIngestionRuns struct {
		runs      map[uint]football.IngestionRun
		created   []uint
		finished  map[uint]string
		createErr error
		listErr   error
	}
	fakeRunStore struct {
		previous football.JobStatus
		startErr error
		failures map[uint]string
		settled  []uint
	}

	fakeBackfiller struct {
		runIDs []uint
		err    error
	}
)

func (f *fakeIngestionRuns) CreateIngestionRun(_ context.Context, competitionID uint) (football.JobRun, error) {
	if f.createErr != nil {
		return football.JobRun{}, f.createErr
	}

	f.created = append(f.created, competitionID)

	return football.JobRun{RunID: uint(len(f.created)), JobType: football.IngestionJob, CompetitionID: competitionID}, nil
}

func (f *fakeIngestionRuns) FinishIngestionRun(_ context.Context, runID uint, failure string) error {
	if f.finished == nil {
		f.finished = map[uint]string{}
	}

	f.finished[runID] = failure

	return nil
}

func (f *fakeIngestionRuns) ListLastIngestionRuns(context.Context) (map[uint]football.IngestionRun, error) {
	return f.runs, f.listErr
}

func (f fakeAvailableCompetitionClient) GetCompetitions(context.Context) ([]football.Competition, error) {
	if f.err != nil {
		return nil, f.err
	}

	return f.competitions, nil
}

func (f fakeCompetitionLister) ListCompetitions(context.Context) ([]football.CompetitionSummary, error) {
	if f.err != nil {
		return nil, f.err
	}

	return f.summaries, nil
}

func (f *fakeIngestionPublisher) PublishIngestionRequested(_ context.Context, runID, competitionID uint) error {
	if f.err != nil {
		return f.err
	}

	f.runIDs = append(f.runIDs, runID)
	f.competitionIDs = append(f.competitionIDs, competitionID)
	return nil
}

func (f *fakeRunStore) StartJobRun(context.Context, uint) (football.JobStatus, error) {
	return f.previous, f.startErr
}

func (f *fakeRunStore) FinishIngestionRun(_ context.Context, runID uint, failure string) error {
	if f.failures == nil {
		f.failures = map[uint]string{}
	}

	f.failures[runID] = failure

	return nil
}

func (f *fakeRunStore) SettleIngestionRun(_ context.Context, runID uint) error {
	f.settled = append(f.settled, runID)

	return nil
}

func (f *fakeBackfiller) Execute(ctx context.Context, _ uint) error {
	f.runIDs = append(f.runIDs, event.RunIDFrom(ctx))

	return f.err
}

func TestListAvailableCompetitions_Execute(t *testing.T) {
	t.Parallel()

	t.Run("enriches catalog with local status and sorts by name", func(t *testing.T) {
		t.Parallel()

		client := fakeAvailableCompetitionClient{
			competitions: []football.Competition{
				{CompetitionID: 17, Name: "FIFA World Cup™", Gender: football.Male, AgeType: football.Main},
				{CompetitionID: 103, Name: "FIFA Women's World Cup™", Gender: football.Female, AgeType: football.Main},
				{CompetitionID: 101, Name: "FIFA Confederations Cup™", Gender: football.Male, AgeType: football.Main},
			},
		}
		repo := fakeCompetitionLister{
			summaries: []football.CompetitionSummary{
				{
					Competition: football.Competition{CompetitionID: 17, Name: "FIFA World Cup™", Gender: football.Male, AgeType: football.Main},
					Seasons:     23,
				},
			},
		}

		got, err := usecase.NewListAvailableCompetitions(client, repo, &fakeIngestionRuns{runs: map[uint]football.IngestionRun{
			17: {JobRun: football.JobRun{RunID: 4, CompetitionID: 17}},
		}}).Execute(t.Context())
		if err != nil {
			t.Fatal(err)
		}

		want := []football.AvailableCompetition{
			{Competition: football.Competition{CompetitionID: 101, Name: "FIFA Confederations Cup™", Gender: football.Male, AgeType: football.Main}, Ingested: false, Seasons: 0},
			{Competition: football.Competition{CompetitionID: 103, Name: "FIFA Women's World Cup™", Gender: football.Female, AgeType: football.Main}, Ingested: false, Seasons: 0},
			{Competition: football.Competition{CompetitionID: 17, Name: "FIFA World Cup™", Gender: football.Male, AgeType: football.Main}, Ingested: true, Seasons: 23,
				LastRun: &football.IngestionRun{JobRun: football.JobRun{RunID: 4, CompetitionID: 17}}},
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got %+v, want %+v", got, want)
		}
	})

	t.Run("propagates FIFA client error", func(t *testing.T) {
		t.Parallel()

		wantErr := errors.New("fifa unavailable")
		_, err := usecase.NewListAvailableCompetitions(
			fakeAvailableCompetitionClient{err: wantErr},
			fakeCompetitionLister{},
			&fakeIngestionRuns{},
		).Execute(t.Context())
		if !errors.Is(err, wantErr) {
			t.Errorf("err = %v, want %v", err, wantErr)
		}
	})

	t.Run("propagates repository error", func(t *testing.T) {
		t.Parallel()

		wantErr := errors.New("db unavailable")
		_, err := usecase.NewListAvailableCompetitions(
			fakeAvailableCompetitionClient{},
			fakeCompetitionLister{err: wantErr},
			&fakeIngestionRuns{},
		).Execute(t.Context())
		if !errors.Is(err, wantErr) {
			t.Errorf("err = %v, want %v", err, wantErr)
		}
	})
}

func TestRequestIngestion_Execute(t *testing.T) {
	t.Parallel()

	t.Run("records the run and publishes it with the competition", func(t *testing.T) {
		t.Parallel()

		runs, pub := &fakeIngestionRuns{}, &fakeIngestionPublisher{}

		run, err := usecase.NewRequestIngestion(runs, pub).Execute(t.Context(), 103)
		if err != nil {
			t.Fatal(err)
		}

		if run.RunID != 1 || run.CompetitionID != 103 {
			t.Errorf("run = %+v, want run 1 of competition 103", run)
		}

		if len(pub.competitionIDs) != 1 || pub.competitionIDs[0] != 103 || pub.runIDs[0] != 1 {
			t.Errorf("published run %v competition %v, want run [1] competition [103]", pub.runIDs, pub.competitionIDs)
		}
	})

	t.Run("a competition with a run active conflicts without publishing", func(t *testing.T) {
		t.Parallel()

		pub := &fakeIngestionPublisher{}
		runs := &fakeIngestionRuns{createErr: football.ErrConflict}

		if _, err := usecase.NewRequestIngestion(runs, pub).Execute(t.Context(), 103); !errors.Is(err, football.ErrConflict) {
			t.Errorf("err = %v, want ErrConflict", err)
		}

		if len(pub.competitionIDs) != 0 {
			t.Errorf("published = %v, want none", pub.competitionIDs)
		}
	})

	t.Run("a publish failure closes the run as failed", func(t *testing.T) {
		t.Parallel()

		wantErr := errors.New("redis unavailable")
		runs := &fakeIngestionRuns{}

		if _, err := usecase.NewRequestIngestion(runs, &fakeIngestionPublisher{err: wantErr}).Execute(t.Context(), 103); !errors.Is(err, wantErr) {
			t.Errorf("err = %v, want %v", err, wantErr)
		}

		if reason, ok := runs.finished[1]; !ok || reason == "" {
			t.Errorf("finished = %v, want run 1 failed with a reason", runs.finished)
		}
	})
}

func TestRunIngestion_Execute(t *testing.T) {
	t.Parallel()

	cmd := event.CompetitionIngestion{RunID: 4, CompetitionID: 17}

	t.Run("backfills with the run in the context and settles it", func(t *testing.T) {
		t.Parallel()

		store, backfill := &fakeRunStore{}, &fakeBackfiller{}
		if err := usecase.NewRunIngestion(store, backfill).Execute(t.Context(), cmd); err != nil {
			t.Fatal(err)
		}

		if len(backfill.runIDs) != 1 || backfill.runIDs[0] != 4 {
			t.Errorf("backfill run = %v, want [4]", backfill.runIDs)
		}

		if len(store.settled) != 1 || store.settled[0] != 4 {
			t.Errorf("settled = %v, want [4]", store.settled)
		}
	})

	t.Run("a run already succeeded is left alone", func(t *testing.T) {
		t.Parallel()

		backfill := &fakeBackfiller{}
		if err := usecase.NewRunIngestion(&fakeRunStore{previous: football.JobSucceeded}, backfill).Execute(t.Context(), cmd); err != nil {
			t.Fatal(err)
		}

		if len(backfill.runIDs) != 0 {
			t.Errorf("backfill ran %v, want none", backfill.runIDs)
		}
	})

	t.Run("a backfill failure is recorded on the run and returned", func(t *testing.T) {
		t.Parallel()

		wantErr := errors.New("fifa down")
		store := &fakeRunStore{}

		if err := usecase.NewRunIngestion(store, &fakeBackfiller{err: wantErr}).Execute(t.Context(), cmd); !errors.Is(err, wantErr) {
			t.Fatalf("err = %v, want %v", err, wantErr)
		}

		if store.failures[4] != wantErr.Error() || len(store.settled) != 0 {
			t.Errorf("failures = %v settled = %v, want run 4 failed and not settled", store.failures, store.settled)
		}
	})

	t.Run("an unknown run fails before backfilling", func(t *testing.T) {
		t.Parallel()

		backfill := &fakeBackfiller{}
		store := &fakeRunStore{startErr: football.ErrRecordNotFound}

		if err := usecase.NewRunIngestion(store, backfill).Execute(t.Context(), cmd); !errors.Is(err, football.ErrRecordNotFound) {
			t.Errorf("err = %v, want ErrRecordNotFound", err)
		}

		if len(backfill.runIDs) != 0 {
			t.Errorf("backfill ran %v, want none", backfill.runIDs)
		}
	})
}
