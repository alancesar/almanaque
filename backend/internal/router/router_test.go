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

	guard := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "admin" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}

			next.ServeHTTP(w, r)
		})
	}

	h := router.New(slog.New(slog.NewTextHandler(io.Discard, nil)), router.Routes{
		Admin:        resource("admin"),
		AdminAuth:    resource("auth"),
		AdminGuard:   guard,
		Competitions: resource("competitions"),
		Seasons:      resource("seasons"),
		Stadiums:     resource("stadiums"),
		Matches:      resource("matches"),
		Teams:        resource("teams"),
		Players:      resource("players"),
	})

	tests := []struct {
		target   string
		wantBody string
	}{
		{"/api/admin/auth/login", "auth"},
		{"/api/competitions", "competitions"},
		{"/api/seasons/1/overview", "seasons"},
		{"/api/stadiums/1", "stadiums"},
		{"/api/matches/1", "matches"},
		{"/api/players/awards", "players"},
		{"/api/teams/1", "teams"},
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

	for _, target := range []string{"/nope", "/competitions", "/matches/1"} {
		t.Run("404 "+target, func(t *testing.T) {
			t.Parallel()

			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, nil))

			if rec.Code != http.StatusNotFound {
				t.Errorf("status = %d, want 404", rec.Code)
			}
		})
	}

	t.Run("admin is guarded", func(t *testing.T) {
		t.Parallel()

		for _, target := range []string{"/api/admin/competitions", "/api/admin/flags/x"} {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, nil))

			if rec.Code != http.StatusUnauthorized {
				t.Errorf("%s without credentials: status = %d, want 401", target, rec.Code)
			}

			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, nil)
			req.Header.Set("Authorization", "admin")

			rec = httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK || rec.Body.String() != "admin" {
				t.Errorf("%s with credentials: status = %d, body = %q, want 200 admin", target, rec.Code, rec.Body.String())
			}
		}
	})
}
