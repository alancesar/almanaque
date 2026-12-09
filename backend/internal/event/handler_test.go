package event

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	domainevent "fifa-dataset/pkg/event"
	"fifa-dataset/pkg/football"

	"github.com/ThreeDotsLabs/watermill/message"
)

type (
	fakeCompetitionExecutor struct {
		competitionIDs []uint
		err            error
	}

	fakeSeasonExecutor struct {
		seasons []football.Season
		err     error
	}

	fakeMatchExecutor struct {
		matchIDs []uint
		err      error
	}
)

func (f *fakeCompetitionExecutor) Execute(_ context.Context, competitionID uint) error {
	if f.err != nil {
		return f.err
	}

	f.competitionIDs = append(f.competitionIDs, competitionID)
	return nil
}

func (f *fakeSeasonExecutor) Execute(_ context.Context, season football.Season) error {
	if f.err != nil {
		return f.err
	}

	f.seasons = append(f.seasons, season)
	return nil
}

func (f *fakeMatchExecutor) Execute(_ context.Context, matchID uint) error {
	if f.err != nil {
		return f.err
	}

	f.matchIDs = append(f.matchIDs, matchID)
	return nil
}

func TestSeasonEventHandler_Handle(t *testing.T) {
	t.Parallel()

	season := football.Season{SeasonID: 255711, CompetitionID: 17}
	payload, err := json.Marshal(domainevent.Season{Type: domainevent.SeasonSaved, Payload: season})
	if err != nil {
		t.Fatal(err)
	}

	t.Run("executes with the event's season", func(t *testing.T) {
		t.Parallel()

		exec := &fakeSeasonExecutor{}
		h := NewSeasonEventHandler(exec)

		if err := h.Handle(message.NewMessage("id", payload)); err != nil {
			t.Fatal(err)
		}

		if !reflect.DeepEqual(exec.seasons, []football.Season{season}) {
			t.Errorf("executed seasons = %+v, want [%+v]", exec.seasons, season)
		}
	})

	t.Run("fails on malformed payload without executing", func(t *testing.T) {
		t.Parallel()

		exec := &fakeSeasonExecutor{}
		h := NewSeasonEventHandler(exec)

		if err := h.Handle(message.NewMessage("id", []byte("not json"))); err == nil {
			t.Fatal("want error, got nil")
		}

		if len(exec.seasons) != 0 {
			t.Errorf("executed seasons = %+v, want none", exec.seasons)
		}
	})

	t.Run("propagates executor errors", func(t *testing.T) {
		t.Parallel()

		wantErr := errors.New("executor failed")
		h := NewSeasonEventHandler(&fakeSeasonExecutor{err: wantErr})

		if err := h.Handle(message.NewMessage("id", payload)); !errors.Is(err, wantErr) {
			t.Errorf("err = %v, want %v", err, wantErr)
		}
	})
}

func TestMatchSavedHandler_Handle(t *testing.T) {
	t.Parallel()

	match := football.Match{MatchKey: football.MatchKey{MatchID: 400128145}}
	payload, err := json.Marshal(domainevent.Match{Type: domainevent.MatchSaved, Payload: match})
	if err != nil {
		t.Fatal(err)
	}

	t.Run("fetches details for the event's match", func(t *testing.T) {
		t.Parallel()

		fetcher := &fakeMatchExecutor{}
		h := NewMatchSavedHandler(fetcher)

		if err := h.Handle(message.NewMessage("id", payload)); err != nil {
			t.Fatal(err)
		}

		if len(fetcher.matchIDs) != 1 || fetcher.matchIDs[0] != match.MatchID {
			t.Errorf("fetched matchIDs = %v, want [%d]", fetcher.matchIDs, match.MatchID)
		}
	})

	t.Run("fails on malformed payload without fetching", func(t *testing.T) {
		t.Parallel()

		fetcher := &fakeMatchExecutor{}
		h := NewMatchSavedHandler(fetcher)

		if err := h.Handle(message.NewMessage("id", []byte("not json"))); err == nil {
			t.Fatal("want error, got nil")
		}

		if len(fetcher.matchIDs) != 0 {
			t.Errorf("fetched matchIDs = %v, want none", fetcher.matchIDs)
		}
	})

	t.Run("propagates fetcher errors", func(t *testing.T) {
		t.Parallel()

		wantErr := errors.New("fetch failed")
		h := NewMatchSavedHandler(&fakeMatchExecutor{err: wantErr})

		if err := h.Handle(message.NewMessage("id", payload)); !errors.Is(err, wantErr) {
			t.Errorf("err = %v, want %v", err, wantErr)
		}
	})
}

func TestIngestionRequestedHandler_Handle(t *testing.T) {
	t.Parallel()

	payload, err := json.Marshal(domainevent.Competition{
		Type:    domainevent.IngestionRequested,
		Payload: domainevent.CompetitionIngestion{CompetitionID: 103},
	})
	if err != nil {
		t.Fatal(err)
	}

	t.Run("executes with the event's competition ID", func(t *testing.T) {
		t.Parallel()

		exec := &fakeCompetitionExecutor{}
		h := NewIngestionRequestedHandler(exec)

		if err := h.Handle(message.NewMessage("id", payload)); err != nil {
			t.Fatal(err)
		}

		if len(exec.competitionIDs) != 1 || exec.competitionIDs[0] != 103 {
			t.Errorf("executed competitionIDs = %v, want [103]", exec.competitionIDs)
		}
	})

	t.Run("fails on malformed payload without executing", func(t *testing.T) {
		t.Parallel()

		exec := &fakeCompetitionExecutor{}
		h := NewIngestionRequestedHandler(exec)

		if err := h.Handle(message.NewMessage("id", []byte("not json"))); err == nil {
			t.Fatal("want error, got nil")
		}

		if len(exec.competitionIDs) != 0 {
			t.Errorf("executed competitionIDs = %v, want none", exec.competitionIDs)
		}
	})

	t.Run("propagates executor errors", func(t *testing.T) {
		t.Parallel()

		wantErr := errors.New("backfill failed")
		h := NewIngestionRequestedHandler(&fakeCompetitionExecutor{err: wantErr})

		if err := h.Handle(message.NewMessage("id", payload)); !errors.Is(err, wantErr) {
			t.Errorf("err = %v, want %v", err, wantErr)
		}
	})
}
