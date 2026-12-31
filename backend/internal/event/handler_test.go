package event

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	domainevent "almanaque/pkg/event"
	"almanaque/pkg/football"

	"github.com/ThreeDotsLabs/watermill/message"
)

type (
	playerPhotoExecutorSpy struct {
		got football.PlayerPhoto
		err error
	}

	fakeCompetitionExecutor struct {
		competitionIDs []uint
		err            error
	}

	fakeSeasonExecutor struct {
		seasons []football.Season
		err     error
	}

	fakeRecomputeExecutor struct {
		runs []domainevent.SeasonStatsRecomputeRun
		err  error
	}

	fakePlayerPhotosExecutor struct {
		runID uint
	}

	fakePhotosExecutor struct {
		runs []domainevent.StadiumPhotosDownloadRun
		err  error
	}

	fakeRankingsExecutor struct {
		runs []domainevent.TeamRankingsRefreshRun
		err  error
	}

	fakeMatchExecutor struct {
		matchIDs []uint
		err      error
	}
)

func (f *fakeCompetitionExecutor) Execute(_ context.Context, run domainevent.CompetitionIngestion) error {
	if f.err != nil {
		return f.err
	}

	f.competitionIDs = append(f.competitionIDs, run.CompetitionID)
	return nil
}

func (f *fakeSeasonExecutor) Execute(_ context.Context, season football.Season) error {
	if f.err != nil {
		return f.err
	}

	f.seasons = append(f.seasons, season)
	return nil
}

func (f *fakePlayerPhotosExecutor) Execute(_ context.Context, run domainevent.PlayerPhotosDownloadRun) error {
	f.runID = run.RunID

	return nil
}

func (f *fakePhotosExecutor) Execute(_ context.Context, run domainevent.StadiumPhotosDownloadRun) error {
	if f.err != nil {
		return f.err
	}

	f.runs = append(f.runs, run)
	return nil
}

func (f *fakeRankingsExecutor) Execute(_ context.Context, run domainevent.TeamRankingsRefreshRun) error {
	if f.err != nil {
		return f.err
	}

	f.runs = append(f.runs, run)
	return nil
}

func (f *fakeRecomputeExecutor) Execute(_ context.Context, run domainevent.SeasonStatsRecomputeRun) error {
	if f.err != nil {
		return f.err
	}

	f.runs = append(f.runs, run)
	return nil
}

func (f *fakeMatchExecutor) Execute(_ context.Context, matchID uint) error {
	if f.err != nil {
		return f.err
	}

	f.matchIDs = append(f.matchIDs, matchID)
	return nil
}

func (s *playerPhotoExecutorSpy) Execute(_ context.Context, photo football.PlayerPhoto) error {
	s.got = photo

	return s.err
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

func TestSeasonStatsRecomputeRequestedHandler_Handle(t *testing.T) {
	t.Parallel()

	run := domainevent.SeasonStatsRecomputeRun{RunID: 9, SeasonID: 285023, Force: true}
	payload, err := json.Marshal(domainevent.SeasonStatsRecompute{
		Type:    domainevent.SeasonStatsRecomputeRequested,
		Payload: run,
	})
	if err != nil {
		t.Fatal(err)
	}

	t.Run("executes with the command's run", func(t *testing.T) {
		t.Parallel()

		exec := &fakeRecomputeExecutor{}

		if err := NewSeasonStatsRecomputeRequestedHandler(exec).Handle(message.NewMessage("id", payload)); err != nil {
			t.Fatal(err)
		}

		if !reflect.DeepEqual(exec.runs, []domainevent.SeasonStatsRecomputeRun{run}) {
			t.Errorf("executed runs = %+v, want [%+v]", exec.runs, run)
		}
	})

	t.Run("fails on malformed payload without executing", func(t *testing.T) {
		t.Parallel()

		exec := &fakeRecomputeExecutor{}

		if err := NewSeasonStatsRecomputeRequestedHandler(exec).Handle(message.NewMessage("id", []byte("not json"))); err == nil {
			t.Fatal("want error, got nil")
		}

		if len(exec.runs) != 0 {
			t.Errorf("executed runs = %+v, want none", exec.runs)
		}
	})

	t.Run("propagates executor errors", func(t *testing.T) {
		t.Parallel()

		wantErr := errors.New("executor failed")
		h := NewSeasonStatsRecomputeRequestedHandler(&fakeRecomputeExecutor{err: wantErr})

		if err := h.Handle(message.NewMessage("id", payload)); !errors.Is(err, wantErr) {
			t.Errorf("err = %v, want %v", err, wantErr)
		}
	})
}

func TestStadiumPhotosDownloadRequestedHandler_Handle(t *testing.T) {
	t.Parallel()

	run := domainevent.StadiumPhotosDownloadRun{RunID: 9, SeasonID: 255711, StadiumID: 400090323}
	payload, err := json.Marshal(domainevent.StadiumPhotosDownload{
		Type:    domainevent.StadiumPhotosDownloadRequested,
		Payload: run,
	})
	if err != nil {
		t.Fatal(err)
	}

	t.Run("executes with the command's run", func(t *testing.T) {
		t.Parallel()

		exec := &fakePhotosExecutor{}

		if err := NewStadiumPhotosDownloadRequestedHandler(exec).Handle(message.NewMessage("id", payload)); err != nil {
			t.Fatal(err)
		}

		if !reflect.DeepEqual(exec.runs, []domainevent.StadiumPhotosDownloadRun{run}) {
			t.Errorf("executed runs = %+v, want [%+v]", exec.runs, run)
		}
	})

	t.Run("fails on malformed payload without executing", func(t *testing.T) {
		t.Parallel()

		exec := &fakePhotosExecutor{}

		if err := NewStadiumPhotosDownloadRequestedHandler(exec).Handle(message.NewMessage("id", []byte("not json"))); err == nil {
			t.Fatal("want error, got nil")
		}

		if len(exec.runs) != 0 {
			t.Errorf("executed runs = %+v, want none", exec.runs)
		}
	})

	t.Run("propagates executor errors", func(t *testing.T) {
		t.Parallel()

		wantErr := errors.New("executor failed")
		h := NewStadiumPhotosDownloadRequestedHandler(&fakePhotosExecutor{err: wantErr})

		if err := h.Handle(message.NewMessage("id", payload)); !errors.Is(err, wantErr) {
			t.Errorf("err = %v, want %v", err, wantErr)
		}
	})
}

func TestTeamRankingsRefreshRequestedHandler_Handle(t *testing.T) {
	t.Parallel()

	run := domainevent.TeamRankingsRefreshRun{RunID: 9}
	payload, err := json.Marshal(domainevent.TeamRankingsRefresh{
		Type:    domainevent.TeamRankingsRefreshRequested,
		Payload: run,
	})
	if err != nil {
		t.Fatal(err)
	}

	t.Run("executes with the command's run", func(t *testing.T) {
		t.Parallel()

		exec := &fakeRankingsExecutor{}

		if err := NewTeamRankingsRefreshRequestedHandler(exec).Handle(message.NewMessage("id", payload)); err != nil {
			t.Fatal(err)
		}

		if !reflect.DeepEqual(exec.runs, []domainevent.TeamRankingsRefreshRun{run}) {
			t.Errorf("executed runs = %+v, want [%+v]", exec.runs, run)
		}
	})

	t.Run("fails on malformed payload without executing", func(t *testing.T) {
		t.Parallel()

		exec := &fakeRankingsExecutor{}

		if err := NewTeamRankingsRefreshRequestedHandler(exec).Handle(message.NewMessage("id", []byte("not json"))); err == nil {
			t.Fatal("want error, got nil")
		}

		if len(exec.runs) != 0 {
			t.Errorf("executed runs = %+v, want none", exec.runs)
		}
	})

	t.Run("propagates executor errors", func(t *testing.T) {
		t.Parallel()

		wantErr := errors.New("executor failed")
		h := NewTeamRankingsRefreshRequestedHandler(&fakeRankingsExecutor{err: wantErr})

		if err := h.Handle(message.NewMessage("id", payload)); !errors.Is(err, wantErr) {
			t.Errorf("err = %v, want %v", err, wantErr)
		}
	})
}

func TestPlayerPhotosDownloadRequestedHandler_Handle(t *testing.T) {
	t.Parallel()

	exec := &fakePlayerPhotosExecutor{}
	h := NewPlayerPhotosDownloadRequestedHandler(exec)

	if err := h.Handle(message.NewMessage("1", []byte(`{"type":"PLAYER_PHOTOS_DOWNLOAD_REQUESTED","payload":{"run_id":9}}`))); err != nil || exec.runID != 9 {
		t.Errorf("run = %d, err = %v, want 9", exec.runID, err)
	}

	if err := h.Handle(message.NewMessage("2", []byte("{"))); err == nil {
		t.Error("a payload that is not JSON was accepted")
	}
}

func TestPlayerPhotoHandler_Handle(t *testing.T) {
	t.Parallel()

	spy := &playerPhotoExecutorSpy{}
	payload := []byte(`{"type":"PLAYER_PHOTO_SAVED","payload":{"player_id":7,"picture_guid":"A","picture_url":"https://digitalhub.fifa.com/a"}}`)

	if err := NewPlayerPhotoHandler(spy).Handle(message.NewMessage("1", payload)); err != nil {
		t.Fatal(err)
	}

	if spy.got.PlayerID != 7 || spy.got.PictureGUID != "A" || spy.got.PictureURL != "https://digitalhub.fifa.com/a" {
		t.Fatalf("got %+v", spy.got)
	}

	if err := NewPlayerPhotoHandler(spy).Handle(message.NewMessage("2", []byte("{"))); err == nil {
		t.Fatal("want a decode error")
	}
}
