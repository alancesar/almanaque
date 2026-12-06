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
	fakeSeasonExecutor struct {
		seasons []football.Season
		err     error
	}

	fakeMatchDetailsFetcher struct {
		matchIDs []uint
		err      error
	}
)

func (f *fakeSeasonExecutor) Execute(_ context.Context, season football.Season) error {
	if f.err != nil {
		return f.err
	}

	f.seasons = append(f.seasons, season)
	return nil
}

func (f *fakeMatchDetailsFetcher) Execute(_ context.Context, matchID uint) error {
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

		fetcher := &fakeMatchDetailsFetcher{}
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

		fetcher := &fakeMatchDetailsFetcher{}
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
		h := NewMatchSavedHandler(&fakeMatchDetailsFetcher{err: wantErr})

		if err := h.Handle(message.NewMessage("id", payload)); !errors.Is(err, wantErr) {
			t.Errorf("err = %v, want %v", err, wantErr)
		}
	})
}
