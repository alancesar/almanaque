package admin_test

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"fifa-dataset/internal/adminevents"
	"fifa-dataset/internal/handler"
	"fifa-dataset/internal/handler/admin"
	"fifa-dataset/pkg/football"
)

type (
	fakeAvailableLister struct {
		items []football.AvailableCompetition
		err   error
	}

	fakeRequester struct {
		competitionIDs []uint
		err            error
	}

	fakeIngestionGetter struct {
		run football.IngestionRun
		err error
	}

	fakeStatsLister struct {
		err error
	}

	fakeStatsRequester struct {
		seasonIDs []uint
		forces    []bool
		err       error
	}

	fakeAllStatsRequester struct {
		forces []bool
		err    error
	}

	fakePhotosLister struct {
		seasonIDs []uint
		err       error
	}

	fakePhotosRequester struct {
		calls [][2]uint
		err   error
	}

	fakeRankingsGetter struct {
		err error
	}

	fakeRankingsRequester struct {
		calls int
		err   error
	}

	fakeFlagLister struct {
		flags []football.FeatureFlag
		err   error
	}

	fakeFlagSetter struct {
		names   []string
		enabled []bool
		err     error
	}
)

func (f fakeAvailableLister) Execute(context.Context) ([]football.AvailableCompetition, error) {
	return f.items, f.err
}

func (f *fakeRequester) Execute(_ context.Context, competitionID uint) (football.JobRun, error) {
	if f.err != nil {
		return football.JobRun{}, f.err
	}

	f.competitionIDs = append(f.competitionIDs, competitionID)

	return football.JobRun{RunID: 5, JobType: football.IngestionJob, CompetitionID: competitionID}, nil
}

func (f fakeIngestionGetter) Execute(context.Context, uint) (football.IngestionRun, error) {
	return f.run, f.err
}

func (f fakeStatsLister) Execute(context.Context) ([]football.SeasonStatsStatus, error) {
	return nil, f.err
}

func (f *fakeStatsRequester) Execute(_ context.Context, seasonID uint, force bool) (football.JobRun, error) {
	if f.err != nil {
		return football.JobRun{}, f.err
	}

	f.seasonIDs = append(f.seasonIDs, seasonID)
	f.forces = append(f.forces, force)

	return football.JobRun{RunID: 7, SeasonID: seasonID, Force: force}, nil
}

func (f *fakeAllStatsRequester) Execute(_ context.Context, force bool) (football.SeasonStatsRequest, error) {
	if f.err != nil {
		return football.SeasonStatsRequest{}, f.err
	}

	f.forces = append(f.forces, force)

	return football.SeasonStatsRequest{Queued: 3, Skipped: 1}, nil
}

func (f *fakePhotosLister) Execute(_ context.Context, seasonID uint) (football.SeasonStadiumPhotos, error) {
	f.seasonIDs = append(f.seasonIDs, seasonID)

	return football.SeasonStadiumPhotos{SeasonID: seasonID, Photos: []football.StadiumPhoto{}}, f.err
}

func (f *fakePhotosRequester) Execute(_ context.Context, seasonID, stadiumID uint) (football.JobRun, error) {
	if f.err != nil {
		return football.JobRun{}, f.err
	}

	f.calls = append(f.calls, [2]uint{seasonID, stadiumID})

	return football.JobRun{RunID: 5, SeasonID: seasonID}, nil
}

func (f fakeRankingsGetter) Execute(context.Context) (football.TeamRankingsStatus, error) {
	return football.TeamRankingsStatus{Genders: []football.GenderRanking{{Gender: football.Female, Teams: 205}}}, f.err
}

func (f *fakeRankingsRequester) Execute(context.Context) (football.JobRun, error) {
	if f.err != nil {
		return football.JobRun{}, f.err
	}

	f.calls++

	return football.JobRun{RunID: 6}, nil
}

func (f fakeFlagLister) Execute(context.Context) ([]football.FeatureFlag, error) {
	return f.flags, f.err
}

func (f *fakeFlagSetter) Execute(_ context.Context, name string, enabled bool) (football.FeatureFlag, error) {
	if f.err != nil {
		return football.FeatureFlag{}, f.err
	}

	f.names = append(f.names, name)
	f.enabled = append(f.enabled, enabled)

	return football.FeatureFlag{Name: name, Enabled: enabled}, nil
}

func TestHandler_Routes(t *testing.T) {
	t.Parallel()

	responder := handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))
	h := admin.NewHandler(responder, fakeAvailableLister{}, &fakeRequester{}, fakeIngestionGetter{}, statsUsecases(nil), photosUsecases(nil), rankingsUsecases(nil), admin.FeatureFlags{}).Routes()

	tests := []struct {
		method string
		target string
		status int
	}{
		{http.MethodGet, "/competitions", http.StatusOK},
		{http.MethodPost, "/competitions/103/ingest", http.StatusAccepted},
		{http.MethodPost, "/competitions/0/ingest", http.StatusBadRequest},
		{http.MethodPost, "/competitions/abc/ingest", http.StatusBadRequest},
		{http.MethodGet, "/seasons/stats", http.StatusOK},
		{http.MethodPost, "/seasons/255711/stats/recompute", http.StatusAccepted},
		{http.MethodPost, "/seasons/255711/stats/recompute?force=true", http.StatusAccepted},
		{http.MethodPost, "/seasons/0/stats/recompute", http.StatusBadRequest},
		{http.MethodPost, "/seasons/abc/stats/recompute", http.StatusBadRequest},
		{http.MethodPost, "/seasons/255711/stats/recompute?force=maybe", http.StatusBadRequest},
		{http.MethodPost, "/seasons/stats/recompute", http.StatusAccepted},
		{http.MethodPost, "/seasons/stats/recompute?force=maybe", http.StatusBadRequest},
		{http.MethodGet, "/seasons/0/stadium-photos", http.StatusBadRequest},
		{http.MethodPost, "/seasons/255711/stadium-photos/download", http.StatusAccepted},
		{http.MethodPost, "/seasons/abc/stadium-photos/download", http.StatusBadRequest},
		{http.MethodPost, "/seasons/255711/stadium-photos/400017978/download", http.StatusAccepted},
		{http.MethodPost, "/seasons/255711/stadium-photos/0/download", http.StatusBadRequest},
		{http.MethodPost, "/seasons/255711/stadium-photos/abc/download", http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.method+" "+tt.target, func(t *testing.T) {
			t.Parallel()

			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), tt.method, tt.target, nil))

			if rec.Code != tt.status {
				t.Errorf("status = %d, want %d", rec.Code, tt.status)
			}

			if tt.status == http.StatusOK && strings.TrimSpace(rec.Body.String()) != "[]" {
				t.Errorf("body = %s, want []", rec.Body.String())
			}
		})
	}
}

func TestHandler_IngestCompetition(t *testing.T) {
	t.Parallel()

	t.Run("enqueues competition and returns 202 payload", func(t *testing.T) {
		t.Parallel()

		req := &fakeRequester{}
		responder := handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))
		h := admin.NewHandler(responder, fakeAvailableLister{}, req, fakeIngestionGetter{}, statsUsecases(nil), photosUsecases(nil), rankingsUsecases(nil), admin.FeatureFlags{}).Routes()

		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/competitions/103/ingest", nil))

		if rec.Code != http.StatusAccepted {
			t.Fatalf("status = %d, want 202", rec.Code)
		}

		if len(req.competitionIDs) != 1 || req.competitionIDs[0] != 103 {
			t.Errorf("competitionIDs = %v, want [103]", req.competitionIDs)
		}

		var run football.JobRun
		if err := json.Unmarshal(rec.Body.Bytes(), &run); err != nil {
			t.Fatal(err)
		}
		if run.RunID != 5 || run.CompetitionID != 103 {
			t.Errorf("run = %+v, want run 5 of competition 103", run)
		}
	})

	t.Run("returns 409 when the competition has a run active", func(t *testing.T) {
		t.Parallel()

		responder := handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))
		h := admin.NewHandler(responder, fakeAvailableLister{}, &fakeRequester{err: football.ErrConflict}, fakeIngestionGetter{}, statsUsecases(nil), photosUsecases(nil), rankingsUsecases(nil), admin.FeatureFlags{}).Routes()

		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/competitions/103/ingest", nil))

		if rec.Code != http.StatusConflict {
			t.Errorf("status = %d, want 409", rec.Code)
		}
	})

	t.Run("returns 500 when requester fails", func(t *testing.T) {
		t.Parallel()

		responder := handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))
		h := admin.NewHandler(responder, fakeAvailableLister{}, &fakeRequester{err: errors.New("broker down")}, fakeIngestionGetter{}, statsUsecases(nil), photosUsecases(nil), rankingsUsecases(nil), admin.FeatureFlags{}).Routes()

		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/competitions/103/ingest", nil))

		if rec.Code != http.StatusInternalServerError {
			t.Errorf("status = %d, want 500", rec.Code)
		}
	})
}

func TestHandler_GetIngestion(t *testing.T) {
	t.Parallel()

	newHandler := func(getter fakeIngestionGetter) http.Handler {
		responder := handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))

		return admin.NewHandler(responder, fakeAvailableLister{}, &fakeRequester{}, getter, statsUsecases(nil), photosUsecases(nil), rankingsUsecases(nil), admin.FeatureFlags{}).Routes()
	}

	t.Run("serves the latest run with its seasons", func(t *testing.T) {
		t.Parallel()

		getter := fakeIngestionGetter{run: football.IngestionRun{
			JobRun:  football.JobRun{RunID: 5, CompetitionID: 17},
			Seasons: []football.SeasonIngestion{{SeasonID: 255711, StepsTotal: 12, StepsDone: 3}},
		}}
		rec := httptest.NewRecorder()
		newHandler(getter).ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/competitions/17/ingestion", nil))

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}

		var run football.IngestionRun
		if err := json.Unmarshal(rec.Body.Bytes(), &run); err != nil {
			t.Fatal(err)
		}

		if run.RunID != 5 || len(run.Seasons) != 1 || run.Seasons[0].StepsDone != 3 {
			t.Errorf("run = %+v, want run 5 with one season at 3 steps", run)
		}
	})

	t.Run("answers 404 for a competition without a run", func(t *testing.T) {
		t.Parallel()

		rec := httptest.NewRecorder()
		newHandler(fakeIngestionGetter{err: football.ErrRecordNotFound}).ServeHTTP(rec,
			httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/competitions/17/ingestion", nil))

		if rec.Code != http.StatusNotFound {
			t.Errorf("status = %d, want 404", rec.Code)
		}
	})

	t.Run("rejects an invalid competition ID", func(t *testing.T) {
		t.Parallel()

		rec := httptest.NewRecorder()
		newHandler(fakeIngestionGetter{}).ServeHTTP(rec,
			httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/competitions/0/ingestion", nil))

		if rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want 400", rec.Code)
		}
	})
}

func TestHandler_RecomputeSeasonStats(t *testing.T) {
	t.Parallel()

	newHandler := func(stats admin.SeasonStats) http.Handler {
		responder := handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))

		return admin.NewHandler(responder, fakeAvailableLister{}, &fakeRequester{}, fakeIngestionGetter{}, stats, photosUsecases(nil), rankingsUsecases(nil), admin.FeatureFlags{}).Routes()
	}

	t.Run("queues the season with the force flag", func(t *testing.T) {
		t.Parallel()

		requester := &fakeStatsRequester{}
		rec := httptest.NewRecorder()
		newHandler(statsUsecases(requester)).ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(),
			http.MethodPost, "/seasons/255711/stats/recompute?force=true", nil))

		if rec.Code != http.StatusAccepted {
			t.Fatalf("status = %d, want 202", rec.Code)
		}

		if len(requester.seasonIDs) != 1 || requester.seasonIDs[0] != 255711 || !requester.forces[0] {
			t.Errorf("requested seasons = %v forces = %v, want [255711] [true]", requester.seasonIDs, requester.forces)
		}

		var run football.JobRun
		if err := json.Unmarshal(rec.Body.Bytes(), &run); err != nil {
			t.Fatal(err)
		}

		if run.RunID != 7 || run.SeasonID != 255711 || !run.Force {
			t.Errorf("run = %+v, want run 7 of season 255711 forced", run)
		}
	})

	tests := []struct {
		name   string
		err    error
		status int
	}{
		{"unknown season", football.ErrRecordNotFound, http.StatusNotFound},
		{"run already active", football.ErrConflict, http.StatusConflict},
		{"broker down", errors.New("broker down"), http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rec := httptest.NewRecorder()
			newHandler(statsUsecases(&fakeStatsRequester{err: tt.err})).ServeHTTP(rec,
				httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/seasons/255711/stats/recompute", nil))

			if rec.Code != tt.status {
				t.Errorf("status = %d, want %d", rec.Code, tt.status)
			}
		})
	}

	t.Run("all seasons reports queued and skipped", func(t *testing.T) {
		t.Parallel()

		rec := httptest.NewRecorder()
		newHandler(statsUsecases(nil)).ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(),
			http.MethodPost, "/seasons/stats/recompute", nil))

		var body football.SeasonStatsRequest
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}

		if body.Queued != 3 || body.Skipped != 1 {
			t.Errorf("body = %+v, want {Queued:3 Skipped:1}", body)
		}
	})
}

// statsUsecases wires the season statistics usecases from fakes; a nil
// requester gets an empty one.
func TestHandler_FeatureFlags(t *testing.T) {
	t.Parallel()

	newHandler := func(flags admin.FeatureFlags) http.Handler {
		responder := handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))

		return admin.NewHandler(responder, fakeAvailableLister{}, &fakeRequester{}, fakeIngestionGetter{},
			statsUsecases(nil), photosUsecases(nil), rankingsUsecases(nil), flags).Routes()
	}

	t.Run("lists the flags", func(t *testing.T) {
		t.Parallel()

		lister := fakeFlagLister{flags: []football.FeatureFlag{{Name: "show-upcoming-seasons", Enabled: true}}}
		rec := httptest.NewRecorder()
		newHandler(admin.FeatureFlags{Lister: lister}).ServeHTTP(rec,
			httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/flags", nil))

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}

		var got []football.FeatureFlag
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}

		if len(got) != 1 || got[0].Name != "show-upcoming-seasons" || !got[0].Enabled {
			t.Errorf("flags = %+v, want show-upcoming-seasons on", got)
		}
	})

	t.Run("turns a flag on", func(t *testing.T) {
		t.Parallel()

		setter := &fakeFlagSetter{}
		rec := httptest.NewRecorder()
		newHandler(admin.FeatureFlags{Setter: setter}).ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(),
			http.MethodPut, "/flags/show-upcoming-seasons", strings.NewReader(`{"enabled": true}`)))

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}

		if len(setter.names) != 1 || setter.names[0] != "show-upcoming-seasons" || !setter.enabled[0] {
			t.Errorf("set = %v %v, want show-upcoming-seasons on", setter.names, setter.enabled)
		}
	})

	t.Run("rejects a body without enabled", func(t *testing.T) {
		t.Parallel()

		for _, body := range []string{``, `{}`, `{"enabled": "yes"}`, `not json`} {
			setter := &fakeFlagSetter{}
			rec := httptest.NewRecorder()
			newHandler(admin.FeatureFlags{Setter: setter}).ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(),
				http.MethodPut, "/flags/show-upcoming-seasons", strings.NewReader(body)))

			if rec.Code != http.StatusBadRequest {
				t.Errorf("body %q: status = %d, want 400", body, rec.Code)
			}

			if len(setter.names) != 0 {
				t.Errorf("body %q: flag was set", body)
			}
		}
	})

	t.Run("answers 404 for an unknown flag", func(t *testing.T) {
		t.Parallel()

		setter := &fakeFlagSetter{err: football.ErrRecordNotFound}
		rec := httptest.NewRecorder()
		newHandler(admin.FeatureFlags{Setter: setter}).ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(),
			http.MethodPut, "/flags/nope", strings.NewReader(`{"enabled": true}`)))

		if rec.Code != http.StatusNotFound {
			t.Errorf("status = %d, want 404", rec.Code)
		}
	})
}

func TestHandler_TeamRankings(t *testing.T) {
	t.Parallel()

	newHandler := func(requester *fakeRankingsRequester) http.Handler {
		responder := handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))

		return admin.NewHandler(responder, fakeAvailableLister{}, &fakeRequester{}, fakeIngestionGetter{},
			statsUsecases(nil), photosUsecases(nil), rankingsUsecases(requester), admin.FeatureFlags{}).Routes()
	}

	t.Run("serves the stored rankings", func(t *testing.T) {
		t.Parallel()

		rec := httptest.NewRecorder()
		newHandler(nil).ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/rankings", nil))

		var got football.TeamRankingsStatus
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || rec.Code != http.StatusOK {
			t.Fatalf("status = %d, err = %v, body = %s", rec.Code, err, rec.Body.String())
		}

		if len(got.Genders) != 1 || got.Genders[0].Teams != 205 {
			t.Errorf("genders = %+v", got.Genders)
		}
	})

	t.Run("queues a refresh", func(t *testing.T) {
		t.Parallel()

		requester := &fakeRankingsRequester{}
		rec := httptest.NewRecorder()
		newHandler(requester).ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/rankings/refresh", nil))

		if rec.Code != http.StatusAccepted || requester.calls != 1 {
			t.Errorf("status = %d, calls = %d, want 202 and 1", rec.Code, requester.calls)
		}
	})

	t.Run("a refresh already active answers 409", func(t *testing.T) {
		t.Parallel()

		rec := httptest.NewRecorder()
		newHandler(&fakeRankingsRequester{err: football.ErrConflict}).ServeHTTP(rec,
			httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/rankings/refresh", nil))

		if rec.Code != http.StatusConflict {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusConflict)
		}
	})
}

func TestHandler_DownloadStadiumPhotos(t *testing.T) {
	t.Parallel()

	newHandler := func(requester *fakePhotosRequester) http.Handler {
		responder := handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))

		return admin.NewHandler(responder, fakeAvailableLister{}, &fakeRequester{}, fakeIngestionGetter{},
			statsUsecases(nil), photosUsecases(requester), rankingsUsecases(nil), admin.FeatureFlags{}).Routes()
	}

	t.Run("queues a season, or one stadium of it", func(t *testing.T) {
		t.Parallel()

		requester := &fakePhotosRequester{}

		for _, target := range []string{"/seasons/9/stadium-photos/download", "/seasons/9/stadium-photos/7/download"} {
			rec := httptest.NewRecorder()
			newHandler(requester).ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodPost, target, nil))

			if rec.Code != http.StatusAccepted {
				t.Fatalf("%s status = %d, want %d", target, rec.Code, http.StatusAccepted)
			}
		}

		want := [][2]uint{{9, 0}, {9, 7}}
		if len(requester.calls) != 2 || requester.calls[0] != want[0] || requester.calls[1] != want[1] {
			t.Errorf("calls = %v, want %v", requester.calls, want)
		}
	})

	tests := []struct {
		name   string
		err    error
		status int
	}{
		{"a run already active answers 409", football.ErrConflict, http.StatusConflict},
		{"an unknown season or stadium answers 404", football.ErrRecordNotFound, http.StatusNotFound},
		{"a stadium without a source answers 400", football.ErrInvalidInput, http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rec := httptest.NewRecorder()
			newHandler(&fakePhotosRequester{err: tt.err}).ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(),
				http.MethodPost, "/seasons/9/stadium-photos/7/download", nil))

			if rec.Code != tt.status {
				t.Errorf("status = %d, want %d", rec.Code, tt.status)
			}
		})
	}
}

func TestHandler_ListStadiumPhotos(t *testing.T) {
	t.Parallel()

	lister := &fakePhotosLister{}
	responder := handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))
	h := admin.NewHandler(responder, fakeAvailableLister{}, &fakeRequester{}, fakeIngestionGetter{},
		statsUsecases(nil), admin.StadiumPhotos{Lister: lister, Requester: &fakePhotosRequester{}}, rankingsUsecases(nil), admin.FeatureFlags{}).Routes()

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/seasons/255711/stadium-photos", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var got football.SeasonStadiumPhotos
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}

	if got.SeasonID != 255711 || len(lister.seasonIDs) != 1 || lister.seasonIDs[0] != 255711 {
		t.Errorf("season = %d, lister called with %v", got.SeasonID, lister.seasonIDs)
	}
}

func TestHandler_Events(t *testing.T) {
	t.Parallel()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	notifiers := make(chan func(string), 1)
	hub := adminevents.NewHub(func(ctx context.Context, notify func(string)) error {
		notifiers <- notify
		<-ctx.Done()

		return ctx.Err()
	}, logger)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	go hub.Run(ctx)

	routes := admin.NewHandler(handler.NewResponder(logger), fakeAvailableLister{}, &fakeRequester{}, fakeIngestionGetter{},
		statsUsecases(nil), photosUsecases(nil), rankingsUsecases(nil), admin.FeatureFlags{}).WithEvents(hub).Routes()
	srv := httptest.NewServer(routes)
	defer srv.Close()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/events", nil)
	if err != nil {
		t.Fatal(err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()

	if got := resp.Header.Get("Content-Type"); got != "text/event-stream" {
		t.Errorf("Content-Type = %q, want text/event-stream", got)
	}

	lines := bufio.NewScanner(resp.Body)
	next := func() string {
		t.Helper()

		if !lines.Scan() {
			t.Fatalf("stream ended: %v", lines.Err())
		}

		return lines.Text()
	}

	if got := next(); got != ": connected" {
		t.Errorf("first line = %q, want the connected comment", got)
	}

	next() // blank line ending the comment

	(<-notifiers)("stadium_photo")

	if got := next(); got != "event: changed" {
		t.Errorf("event line = %q, want %q", got, "event: changed")
	}

	if got := next(); got != `data: {"topic":"photos"}` {
		t.Errorf("data line = %q", got)
	}

	cancel() // the client leaves; srv.Close only returns once the handler did
}

func TestHandler_EventsRouteNeedsASource(t *testing.T) {
	t.Parallel()

	responder := handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))
	h := admin.NewHandler(responder, fakeAvailableLister{}, &fakeRequester{}, fakeIngestionGetter{}, statsUsecases(nil), photosUsecases(nil), rankingsUsecases(nil), admin.FeatureFlags{}).Routes()

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/events", nil))

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404 without an event source", rec.Code)
	}
}

func rankingsUsecases(requester *fakeRankingsRequester) admin.TeamRankings {
	if requester == nil {
		requester = &fakeRankingsRequester{}
	}

	return admin.TeamRankings{Getter: fakeRankingsGetter{}, Requester: requester}
}

func photosUsecases(requester *fakePhotosRequester) admin.StadiumPhotos {
	if requester == nil {
		requester = &fakePhotosRequester{}
	}

	return admin.StadiumPhotos{Lister: &fakePhotosLister{}, Requester: requester}
}

func statsUsecases(requester *fakeStatsRequester) admin.SeasonStats {
	if requester == nil {
		requester = &fakeStatsRequester{}
	}

	return admin.SeasonStats{
		Lister:       fakeStatsLister{},
		Requester:    requester,
		AllRequester: &fakeAllStatsRequester{},
	}
}
