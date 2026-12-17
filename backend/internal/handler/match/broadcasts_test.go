package match_test

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"almanaque/internal/handler"
	"almanaque/internal/handler/match"
	"almanaque/pkg/apperr"
	"almanaque/pkg/football"
)

type (
	fakeBroadcasts struct{}
)

func (fakeBroadcasts) Execute(_ context.Context, _ uint, countryCode string) ([]football.Broadcast, error) {
	switch countryCode {
	case "", "BRA":
		return []football.Broadcast{{MatchID: 400128145, CountryCode: "BRA", ChannelID: 30, Name: "Globoplay"}}, nil
	case "POR":
		return nil, nil
	default:
		return nil, fmt.Errorf("%w: not configured", apperr.ErrInvalidInput)
	}
}

func TestHandler_Broadcasts(t *testing.T) {
	t.Parallel()

	responder := handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))
	h := match.NewHandler(responder, fakeVisibility{hidden: map[uint]bool{777: true}}, fakeGetter{}, fakeDetails{}, fakeTimeline{}, fakeStatistics{}).
		WithBroadcasts(fakeBroadcasts{}).Routes()

	tests := []struct {
		target string
		status int
		body   string
	}{
		{"/400128145/broadcasts", http.StatusOK, "Globoplay"},
		{"/400128145/broadcasts?country=BRA", http.StatusOK, "Globoplay"},
		{"/400128145/broadcasts?country=POR", http.StatusOK, "[]"},
		{"/400128145/broadcasts?country=ARG", http.StatusBadRequest, ""},
		{"/1/broadcasts", http.StatusNotFound, ""},
		{"/400000777/broadcasts", http.StatusNotFound, ""},
		{"/abc/broadcasts", http.StatusBadRequest, ""},
	}

	for _, tt := range tests {
		t.Run(tt.target, func(t *testing.T) {
			t.Parallel()

			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, tt.target, nil))

			if rec.Code != tt.status || !strings.Contains(rec.Body.String(), tt.body) {
				t.Errorf("status = %d, body = %s, want %d containing %q", rec.Code, rec.Body.String(), tt.status, tt.body)
			}
		})
	}
}

func TestHandler_Broadcasts_NotMountedWithoutUsecase(t *testing.T) {
	t.Parallel()

	responder := handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))
	h := match.NewHandler(responder, fakeVisibility{}, fakeGetter{}, fakeDetails{}, fakeTimeline{}, fakeStatistics{}).Routes()

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/400128145/broadcasts", nil))

	if rec.Code != http.StatusNotFound && rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want the route to be absent", rec.Code)
	}
}
