package admin

import (
	"context"
	"errors"
	"testing"
	"time"

	"almanaque/pkg/apperr"
	"almanaque/pkg/event"
	"almanaque/pkg/football"
	"almanaque/pkg/job"
)

type (
	fakeRankingClient struct {
		rankings  map[football.Gender][]football.TeamRanking
		published map[football.Gender]time.Time
		failure   error
	}

	fakeRankingStore struct {
		previous  job.Status
		saved     []football.TeamRanking
		saveErr   error
		finished  []rankingFinish
		created   int
		createErr error
	}

	rankingFinish struct {
		runID   uint
		result  job.TeamRankingsResult
		failure string
	}

	fakeRankingPublisher struct {
		runs []uint
		err  error
	}

	fakeRankingStatus struct {
		genders []job.GenderRanking
		last    *job.Run
	}
)

func (f *fakeRankingClient) GetApprovedRankings(_ context.Context, gender football.Gender) ([]football.TeamRanking, error) {
	if f.failure != nil {
		return nil, f.failure
	}

	return append([]football.TeamRanking(nil), f.rankings[gender]...), nil
}

func (f *fakeRankingClient) GetRankingPublication(_ context.Context, gender football.Gender) (time.Time, error) {
	published, ok := f.published[gender]
	if !ok {
		return time.Time{}, apperr.ErrRecordNotFound
	}

	return published, nil
}

func (f *fakeRankingStore) StartJobRun(context.Context, uint) (job.Status, error) {
	return f.previous, nil
}

func (f *fakeRankingStore) SaveTeamRankings(_ context.Context, rankings []football.TeamRanking) error {
	if f.saveErr != nil {
		return f.saveErr
	}

	f.saved = append(f.saved, rankings...)

	return nil
}

func (f *fakeRankingStore) FinishTeamRankingsRun(_ context.Context, runID uint, result job.TeamRankingsResult, failure string) error {
	f.finished = append(f.finished, rankingFinish{runID, result, failure})

	return nil
}

func (f *fakeRankingStore) CreateTeamRankingsRun(context.Context) (job.Run, error) {
	if f.createErr != nil {
		return job.Run{}, f.createErr
	}

	f.created++

	return job.Run{RunID: uint(f.created)}, nil
}

func (f *fakeRankingPublisher) PublishTeamRankingsRefreshRequested(_ context.Context, runID uint) error {
	if f.err != nil {
		return f.err
	}

	f.runs = append(f.runs, runID)

	return nil
}

func (f fakeRankingStatus) ListGenderRankings(context.Context) ([]job.GenderRanking, error) {
	return f.genders, nil
}

func (f fakeRankingStatus) GetLastTeamRankingsRun(context.Context) (job.Run, error) {
	if f.last == nil {
		return job.Run{}, apperr.ErrRecordNotFound
	}

	return *f.last, nil
}

func TestRunTeamRankingsRefresh_StoresBothGendersWithTheirPublication(t *testing.T) {
	t.Parallel()

	women := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	men := time.Date(2026, 7, 20, 0, 0, 0, 0, time.UTC)
	client := &fakeRankingClient{
		published: map[football.Gender]time.Time{football.Female: women, football.Male: men},
		rankings: map[football.Gender][]football.TeamRanking{
			football.Female: {{TeamID: 1, Gender: football.Female, Points: 2000}, {TeamID: 2, Gender: football.Female, Points: 1900}},
			football.Male:   {{TeamID: 3, Gender: football.Male, Points: 1800}},
		},
	}
	store := &fakeRankingStore{}

	if err := NewRunTeamRankingsRefresh(client, store).Execute(t.Context(), event.TeamRankingsRefreshRun{RunID: 7}); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	if len(store.saved) != 3 {
		t.Fatalf("saved %d rankings, want 3", len(store.saved))
	}

	for _, r := range store.saved {
		want := women
		if r.Gender == football.Male {
			want = men
		}

		if !r.PublishedAt.Equal(want) {
			t.Errorf("team %d published = %v, want %v", r.TeamID, r.PublishedAt, want)
		}
	}

	want := rankingFinish{runID: 7, result: job.TeamRankingsResult{Male: 1, Female: 2}}
	if len(store.finished) != 1 || store.finished[0] != want {
		t.Errorf("finished = %+v, want %+v", store.finished, want)
	}
}

func TestRunTeamRankingsRefresh_SkipsAGenderWithoutPublication(t *testing.T) {
	t.Parallel()

	client := &fakeRankingClient{
		published: map[football.Gender]time.Time{football.Female: time.Now()},
		rankings:  map[football.Gender][]football.TeamRanking{football.Female: {{TeamID: 1}}},
	}
	store := &fakeRankingStore{}

	if err := NewRunTeamRankingsRefresh(client, store).Execute(t.Context(), event.TeamRankingsRefreshRun{RunID: 7}); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	if got := store.finished[0].result; got.Male != 0 || got.Female != 1 {
		t.Errorf("result = %+v, want only women", got)
	}
}

func TestRunTeamRankingsRefresh_AlreadySucceededIsLeftAlone(t *testing.T) {
	t.Parallel()

	store := &fakeRankingStore{previous: job.Succeeded}

	if err := NewRunTeamRankingsRefresh(&fakeRankingClient{}, store).Execute(t.Context(), event.TeamRankingsRefreshRun{RunID: 7}); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	if len(store.saved) != 0 || len(store.finished) != 0 {
		t.Errorf("saved = %d, finished = %d, want none", len(store.saved), len(store.finished))
	}
}

func TestRunTeamRankingsRefresh_FailureFailsTheRunAndIsReturned(t *testing.T) {
	t.Parallel()

	fifaErr := errors.New("fifa down")
	client := &fakeRankingClient{
		published: map[football.Gender]time.Time{football.Male: time.Now(), football.Female: time.Now()},
		failure:   fifaErr,
	}
	store := &fakeRankingStore{}

	err := NewRunTeamRankingsRefresh(client, store).Execute(t.Context(), event.TeamRankingsRefreshRun{RunID: 7})
	if !errors.Is(err, fifaErr) {
		t.Fatalf("error = %v, want %v", err, fifaErr)
	}

	if len(store.finished) != 1 || store.finished[0].failure == "" {
		t.Errorf("finished = %+v, want the run closed as failed", store.finished)
	}
}

func TestRequestTeamRankingsRefresh(t *testing.T) {
	t.Parallel()

	t.Run("queues and publishes", func(t *testing.T) {
		t.Parallel()

		store, pub := &fakeRankingStore{}, &fakeRankingPublisher{}

		run, err := NewRequestTeamRankingsRefresh(store, pub).Execute(t.Context())
		if err != nil || run.RunID != 1 || len(pub.runs) != 1 || pub.runs[0] != 1 {
			t.Fatalf("run = %+v, err = %v, published = %v", run, err, pub.runs)
		}
	})

	t.Run("a run already active is a conflict and publishes nothing", func(t *testing.T) {
		t.Parallel()

		pub := &fakeRankingPublisher{}

		_, err := NewRequestTeamRankingsRefresh(&fakeRankingStore{createErr: apperr.ErrConflict}, pub).Execute(t.Context())
		if !errors.Is(err, apperr.ErrConflict) || len(pub.runs) != 0 {
			t.Fatalf("error = %v, published = %v", err, pub.runs)
		}
	})

	t.Run("a failed publish closes the run", func(t *testing.T) {
		t.Parallel()

		store := &fakeRankingStore{}
		pubErr := errors.New("broker down")

		_, err := NewRequestTeamRankingsRefresh(store, &fakeRankingPublisher{err: pubErr}).Execute(t.Context())
		if !errors.Is(err, pubErr) || len(store.finished) != 1 || store.finished[0].failure == "" {
			t.Fatalf("error = %v, finished = %+v", err, store.finished)
		}
	})
}

func TestGetTeamRankingsStatus(t *testing.T) {
	t.Parallel()

	got, err := NewGetTeamRankingsStatus(fakeRankingStatus{genders: []job.GenderRanking{{Gender: football.Female, Teams: 205}}}).Execute(t.Context())
	if err != nil || len(got.Genders) != 1 || got.LastRun != nil {
		t.Fatalf("got = %+v, err = %v, want one gender and no run", got, err)
	}

	got, err = NewGetTeamRankingsStatus(fakeRankingStatus{last: &job.Run{RunID: 3}}).Execute(t.Context())
	if err != nil || got.LastRun == nil || got.LastRun.RunID != 3 {
		t.Fatalf("got = %+v, err = %v, want run 3", got, err)
	}
}
