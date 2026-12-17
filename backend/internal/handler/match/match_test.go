package match_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"almanaque/internal/handler"
	"almanaque/internal/handler/match"
	"almanaque/pkg/apperr"
	"almanaque/pkg/football"
)

type (
	fakeVisibility struct {
		hidden map[uint]bool
	}

	fakeGetter struct{}

	fakeDetails struct{}

	fakeTimeline struct{}

	fakeStatistics struct{}
)

func (fakeGetter) Execute(_ context.Context, matchID uint) (football.Match, error) {
	if matchID == 1 {
		return football.Match{}, apperr.ErrRecordNotFound
	}

	return football.Match{MatchKey: football.MatchKey{SeasonID: matchID % 1000}}, nil
}

func (f fakeVisibility) Visible(_ context.Context, seasonID uint) (bool, error) {
	return !f.hidden[seasonID], nil
}

func (fakeDetails) Execute(context.Context, uint) (football.MatchDetails, error) {
	return football.MatchDetails{}, nil
}

func (fakeTimeline) Execute(context.Context, uint) (football.MatchTimeline, error) {
	return football.MatchTimeline{}, nil
}

func (fakeStatistics) Execute(context.Context, uint) (football.MatchStatistics, error) {
	return football.MatchStatistics{}, nil
}

func TestHandler_Routes(t *testing.T) {
	t.Parallel()

	responder := handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))
	h := match.NewHandler(responder, fakeVisibility{hidden: map[uint]bool{777: true}}, fakeGetter{}, fakeDetails{}, fakeTimeline{}, fakeStatistics{}).Routes()

	tests := []struct {
		target string
		status int
	}{
		{"/400128145", http.StatusOK},
		{"/400128145/details", http.StatusOK},
		{"/400128145/timeline", http.StatusOK},
		{"/400128145/statistics", http.StatusOK},
		{"/1/statistics", http.StatusNotFound},
		{"/400000777/statistics", http.StatusNotFound},
		{"/abc/statistics", http.StatusBadRequest},
		{"/1", http.StatusNotFound},
		{"/400000777", http.StatusNotFound},
		{"/abc", http.StatusBadRequest},
		{"/abc/timeline", http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.target, func(t *testing.T) {
			t.Parallel()

			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, tt.target, nil))

			if rec.Code != tt.status {
				t.Errorf("status = %d, want %d", rec.Code, tt.status)
			}
		})
	}
}
