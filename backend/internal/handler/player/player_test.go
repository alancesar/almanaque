package player_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"fifa-dataset/internal/handler"
	"fifa-dataset/internal/handler/player"
	"fifa-dataset/pkg/football"
)

type (
	fakeAwards struct{}

	fakeProfile struct {
		playerID uint
		err      error
	}

	fakeSearch struct {
		query string
	}

	fakeStatistics struct {
		playerID uint
		stats    []football.PlayerSeasonStatistics
		err      error
	}
)

func (fakeAwards) Execute(context.Context) ([]football.AwardEntry, error) {
	return nil, nil
}

func (f *fakeProfile) Execute(_ context.Context, playerID uint) (football.PlayerProfile, error) {
	f.playerID = playerID
	return football.PlayerProfile{Player: football.Player{PlayerID: playerID}}, f.err
}

func (f *fakeSearch) Execute(_ context.Context, query string) ([]football.Player, error) {
	f.query = query
	return nil, nil
}

func (f *fakeStatistics) Execute(_ context.Context, playerID uint) ([]football.PlayerSeasonStatistics, error) {
	f.playerID = playerID
	return f.stats, f.err
}

func TestHandler_Lists_RenderEmptyArray(t *testing.T) {
	t.Parallel()

	for _, target := range []string{"/awards", "/search?q=messi"} {
		t.Run(target, func(t *testing.T) {
			t.Parallel()

			rec := get(t, newServer(&fakeProfile{}, &fakeSearch{}, &fakeStatistics{}), target)
			if got := strings.TrimSpace(rec.Body.String()); rec.Code != http.StatusOK || got != "[]" {
				t.Errorf("status = %d, body = %s", rec.Code, got)
			}
		})
	}
}

func TestHandler_Search_PassesQuery(t *testing.T) {
	t.Parallel()

	search := &fakeSearch{}
	get(t, newServer(&fakeProfile{}, search, &fakeStatistics{}), "/search?q=mbapp%C3%A9")

	if search.query != "mbappé" {
		t.Errorf("query = %q, want mbappé", search.query)
	}
}

func TestHandler_Get(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		target string
		err    error
		status int
	}{
		{"serves the profile", "/389867", nil, http.StatusOK},
		{"maps not found to 404", "/1", football.ErrRecordNotFound, http.StatusNotFound},
		{"maps a bad id to 400", "/abc", nil, http.StatusBadRequest},
		{"maps other errors to 500", "/1", errors.New("boom"), http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			profile := &fakeProfile{err: tt.err}

			rec := get(t, newServer(profile, &fakeSearch{}, &fakeStatistics{}), tt.target)
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d", rec.Code, tt.status)
			}

			if tt.status == http.StatusOK && profile.playerID != 389867 {
				t.Errorf("playerID = %d, want 389867", profile.playerID)
			}
		})
	}
}

func TestHandler_Statistics(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		target string
		stats  *fakeStatistics
		status int
		body   string
	}{
		{"empty list renders an empty array", "/389867/statistics", &fakeStatistics{}, http.StatusOK, "[]"},
		{
			"serves the editions",
			"/389867/statistics",
			&fakeStatistics{stats: []football.PlayerSeasonStatistics{{SeasonID: 255711, Year: 2022}}},
			http.StatusOK,
			`"season_id":255711`,
		},
		{"maps a bad id to 400", "/abc/statistics", &fakeStatistics{}, http.StatusBadRequest, ""},
		{"maps other errors to 500", "/1/statistics", &fakeStatistics{err: errors.New("boom")}, http.StatusInternalServerError, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rec := get(t, newServer(&fakeProfile{}, &fakeSearch{}, tt.stats), tt.target)
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d", rec.Code, tt.status)
			}

			if !strings.Contains(rec.Body.String(), tt.body) {
				t.Errorf("body = %s, want it to contain %s", rec.Body.String(), tt.body)
			}
		})
	}
}

func newServer(profile *fakeProfile, search *fakeSearch, stats *fakeStatistics) http.Handler {
	responder := handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))

	return player.NewHandler(responder, fakeAwards{}, profile, search, stats).Routes()
}

func get(t *testing.T, h http.Handler, target string) *httptest.ResponseRecorder {
	t.Helper()

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, nil))

	return rec
}
