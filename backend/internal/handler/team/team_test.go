package team_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"fifa-dataset/internal/handler"
	"fifa-dataset/internal/handler/team"
	"fifa-dataset/pkg/football"
)

type (
	fakeGetter struct{}

	fakeSquad struct {
		teamID, seasonID uint
	}
)

func (fakeGetter) Execute(context.Context, uint) (football.Team, error) {
	return football.Team{}, nil
}

func (f *fakeSquad) Execute(_ context.Context, teamID, seasonID uint) (football.Squad, error) {
	f.teamID, f.seasonID = teamID, seasonID
	return football.Squad{}, nil
}

func TestHandler_Routes(t *testing.T) {
	t.Parallel()

	responder := handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))
	h := team.NewHandler(responder, fakeGetter{}, &fakeSquad{}).Routes()

	tests := []struct {
		target string
		status int
	}{
		{"/1903518", http.StatusOK},
		{"/1903518/seasons/255711/squad", http.StatusOK},
		{"/x", http.StatusBadRequest},
		{"/1903518/seasons/x/squad", http.StatusBadRequest},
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

func TestHandler_Squad_PassesIDs(t *testing.T) {
	t.Parallel()

	squad := &fakeSquad{}
	responder := handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))

	team.NewHandler(responder, fakeGetter{}, squad).Routes().
		ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/1903518/seasons/255711/squad", nil))

	if squad.teamID != 1903518 || squad.seasonID != 255711 {
		t.Errorf("squad args = (%d, %d), want (1903518, 255711)", squad.teamID, squad.seasonID)
	}
}
