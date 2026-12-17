package admin

import (
	"context"
	"errors"
	"testing"

	"almanaque/pkg/event"
	"almanaque/pkg/football"
)

type (
	fakeBroadcastClient struct {
		byCountry map[string][]football.Broadcast
		errs      map[string]error
		asked     []string
	}

	fakeBroadcastRepository struct {
		countries []football.BroadcastCountry
		saved     map[string][]football.Broadcast
		saveErr   error
	}

	fakeBroadcastRuns struct {
		fakeBroadcastRepository
		started  football.JobStatus
		finished *football.BroadcastsResult
		failure  string
	}
)

func (f *fakeBroadcastClient) GetBroadcasts(_ context.Context, _ uint, countryCode string) ([]football.Broadcast, error) {
	f.asked = append(f.asked, countryCode)

	return f.byCountry[countryCode], f.errs[countryCode]
}

func (f *fakeBroadcastRepository) ListBroadcastCountries(_ context.Context, _ uint) ([]football.BroadcastCountry, error) {
	return f.countries, nil
}

func (f *fakeBroadcastRepository) SaveSeasonBroadcasts(_ context.Context, _ uint, countryCode string, broadcasts []football.Broadcast) error {
	if f.saveErr != nil {
		return f.saveErr
	}

	if f.saved == nil {
		f.saved = map[string][]football.Broadcast{}
	}

	f.saved[countryCode] = broadcasts

	return nil
}

func (f *fakeBroadcastRuns) StartJobRun(_ context.Context, _ uint) (football.JobStatus, error) {
	return f.started, nil
}

func (f *fakeBroadcastRuns) FinishBroadcastsRun(_ context.Context, _ uint, result football.BroadcastsResult, failure string) error {
	f.finished, f.failure = &result, failure

	return nil
}

func TestRunBroadcastsRefresh_Execute(t *testing.T) {
	t.Parallel()

	run := event.BroadcastsRefreshRun{RunID: 9, SeasonID: 255711}

	t.Run("fetches an ended season and counts what was stored", func(t *testing.T) {
		t.Parallel()

		c := &fakeBroadcastClient{
			byCountry: map[string][]football.Broadcast{"BRA": {{MatchID: 1, ChannelID: 30}, {MatchID: 1, ChannelID: 25}, {MatchID: 2, ChannelID: 30}}},
			errs:      map[string]error{"POR": errors.New("down")},
		}
		r := &fakeBroadcastRuns{fakeBroadcastRepository: fakeBroadcastRepository{countries: brazilAndPortugal()}}

		if err := NewRunBroadcastsRefresh(c, r).Execute(t.Context(), run); err != nil {
			t.Fatal(err)
		}

		want := football.BroadcastsResult{Countries: 1, Failed: 1, Matches: 2, Channels: 3}
		if r.finished == nil || *r.finished != want || r.failure != "" {
			t.Errorf("finished = %+v (%q), want %+v", r.finished, r.failure, want)
		}
	})

	t.Run("a database error fails the run and is returned", func(t *testing.T) {
		t.Parallel()

		boom := errors.New("db down")
		c := &fakeBroadcastClient{byCountry: map[string][]football.Broadcast{"BRA": {{MatchID: 1, ChannelID: 30}}}}
		r := &fakeBroadcastRuns{fakeBroadcastRepository: fakeBroadcastRepository{countries: brazilAndPortugal(), saveErr: boom}}

		if err := NewRunBroadcastsRefresh(c, r).Execute(t.Context(), run); !errors.Is(err, boom) {
			t.Errorf("err = %v, want %v", err, boom)
		}

		if r.failure == "" {
			t.Error("the run was not recorded as failed")
		}
	})

	t.Run("a run already succeeded is left alone", func(t *testing.T) {
		t.Parallel()

		c := &fakeBroadcastClient{}
		r := &fakeBroadcastRuns{started: football.JobSucceeded}

		if err := NewRunBroadcastsRefresh(c, r).Execute(t.Context(), run); err != nil || len(c.asked) != 0 || r.finished != nil {
			t.Errorf("err = %v, asked = %v, finished = %v, want nothing done", err, c.asked, r.finished)
		}
	})
}

func brazilAndPortugal() []football.BroadcastCountry {
	return []football.BroadcastCountry{{CountryCode: "BRA"}, {CountryCode: "POR"}}
}
