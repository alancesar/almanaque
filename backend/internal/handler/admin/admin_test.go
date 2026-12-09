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

func TestHandler_Routes(t *testing.T) {
	t.Parallel()

	responder := handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))
	h := admin.NewHandler(responder, fakeAvailableLister{}, &fakeRequester{}).Routes()

	tests := []struct {
		method string
		target string
		status int
	}{
		{http.MethodGet, "/competitions", http.StatusOK},
		{http.MethodPost, "/competitions/103/ingest", http.StatusAccepted},
		{http.MethodPost, "/competitions/0/ingest", http.StatusBadRequest},
		{http.MethodPost, "/competitions/abc/ingest", http.StatusBadRequest},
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
		h := admin.NewHandler(responder, fakeAvailableLister{}, req).Routes()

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
		h := admin.NewHandler(responder, fakeAvailableLister{}, &fakeRequester{err: errors.New("broker down")}).Routes()

		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/competitions/103/ingest", nil))

		if rec.Code != http.StatusInternalServerError {
			t.Errorf("status = %d, want 500", rec.Code)
		}
	})
}
