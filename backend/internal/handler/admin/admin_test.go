package admin_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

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
)

func (f fakeAvailableLister) Execute(context.Context) ([]football.AvailableCompetition, error) {
	return f.items, f.err
}

func (f *fakeRequester) Execute(_ context.Context, competitionID uint) error {
	if f.err != nil {
		return f.err
	}

	f.competitionIDs = append(f.competitionIDs, competitionID)
	return nil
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

func TestHandler_Routes(t *testing.T) {
	t.Parallel()

	responder := handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))
	h := admin.NewHandler(responder, fakeAvailableLister{}, &fakeRequester{}, statsUsecases(nil)).Routes()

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
		h := admin.NewHandler(responder, fakeAvailableLister{}, req, statsUsecases(nil)).Routes()

		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/competitions/103/ingest", nil))

		if rec.Code != http.StatusAccepted {
			t.Fatalf("status = %d, want 202", rec.Code)
		}

		if len(req.competitionIDs) != 1 || req.competitionIDs[0] != 103 {
			t.Errorf("competitionIDs = %v, want [103]", req.competitionIDs)
		}

		var body struct {
			CompetitionID uint   `json:"competition_id"`
			Status        string `json:"status"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if body.CompetitionID != 103 || body.Status != "queued" {
			t.Errorf("body = %+v, want {CompetitionID:103 Status:queued}", body)
		}
	})

	t.Run("returns 500 when requester fails", func(t *testing.T) {
		t.Parallel()

		responder := handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))
		h := admin.NewHandler(responder, fakeAvailableLister{}, &fakeRequester{err: errors.New("broker down")}, statsUsecases(nil)).Routes()

		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/competitions/103/ingest", nil))

		if rec.Code != http.StatusInternalServerError {
			t.Errorf("status = %d, want 500", rec.Code)
		}
	})
}

func TestHandler_RecomputeSeasonStats(t *testing.T) {
	t.Parallel()

	newHandler := func(stats admin.SeasonStats) http.Handler {
		responder := handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))

		return admin.NewHandler(responder, fakeAvailableLister{}, &fakeRequester{}, stats).Routes()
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
