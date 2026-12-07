package competition_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"fifa-dataset/internal/handler"
	"fifa-dataset/internal/handler/competition"
	"fifa-dataset/pkg/football"
)

type (
	fakeLister struct{}

	fakeSeasonLister struct {
		competitionID uint
	}
)

func (fakeLister) Execute(context.Context) ([]football.CompetitionSummary, error) {
	return nil, nil
}

func (f *fakeSeasonLister) Execute(_ context.Context, competitionID uint) ([]football.SeasonSummary, error) {
	f.competitionID = competitionID
	return nil, nil
}

func TestHandler_Routes(t *testing.T) {
	t.Parallel()

	responder := handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))
	h := competition.NewHandler(responder, fakeLister{}, &fakeSeasonLister{}).Routes()

	tests := []struct {
		target string
		status int
	}{
		{"/", http.StatusOK},
		{"/17/seasons", http.StatusOK},
		{"/abc/seasons", http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.target, func(t *testing.T) {
			t.Parallel()

			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, tt.target, nil))

			if rec.Code != tt.status {
				t.Errorf("status = %d, want %d", rec.Code, tt.status)
			}

			if tt.status == http.StatusOK && strings.TrimSpace(rec.Body.String()) != "[]" {
				t.Errorf("body = %s, want []", rec.Body.String())
			}
		})
	}
}

func TestHandler_ListSeasons_PassesCompetitionID(t *testing.T) {
	t.Parallel()

	seasons := &fakeSeasonLister{}
	responder := handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))

	competition.NewHandler(responder, fakeLister{}, seasons).Routes().
		ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/17/seasons", nil))

	if seasons.competitionID != 17 {
		t.Errorf("competitionID = %d, want 17", seasons.competitionID)
	}
}
