package router_test

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"fifa-dataset/internal/router"
)

func TestNew(t *testing.T) {
	t.Parallel()

	resource := func(body string) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(body))
		})
	}

	h := router.New(slog.New(slog.NewTextHandler(io.Discard, nil)), router.Routes{
		Competitions: resource("competitions"),
		Seasons:      resource("seasons"),
		Matches:      resource("matches"),
		Teams:        resource("teams"),
	})

	tests := []struct {
		target   string
		wantBody string
	}{
		{"/competitions", "competitions"},
		{"/seasons/1/overview", "seasons"},
		{"/matches/1", "matches"},
		{"/teams/1", "teams"},
		{"/healthz", ""},
	}

	for _, tt := range tests {
		t.Run(tt.target, func(t *testing.T) {
			t.Parallel()

			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, tt.target, nil))

			if rec.Code != http.StatusOK || rec.Body.String() != tt.wantBody {
				t.Errorf("status = %d, body = %q, want 200 %q", rec.Code, rec.Body.String(), tt.wantBody)
			}
		})
	}

	t.Run("unknown path is 404", func(t *testing.T) {
		t.Parallel()

		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/nope", nil))

		if rec.Code != http.StatusNotFound {
			t.Errorf("status = %d, want 404", rec.Code)
		}
	})
}
