package router_test

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"almanaque/internal/router"

	"github.com/go-chi/chi/v5"
	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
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

func TestNew_IgnoresForwardedClientIP(t *testing.T) {
	t.Parallel()

	var got string

	h := router.New(slog.New(slog.NewTextHandler(io.Discard, nil)), router.Routes{
		Competitions: http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { got = r.RemoteAddr }),
		AdminGuard:   func(next http.Handler) http.Handler { return next },
		Admin:        http.NotFoundHandler(),
		AdminAuth:    http.NotFoundHandler(),
		Seasons:      http.NotFoundHandler(),
		Stadiums:     http.NotFoundHandler(),
		Matches:      http.NotFoundHandler(),
		Teams:        http.NotFoundHandler(),
		Players:      http.NotFoundHandler(),
	})

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/competitions", nil)
	want := req.RemoteAddr

	for _, header := range []string{"True-Client-IP", "X-Real-IP", "X-Forwarded-For"} {
		req.Header.Set(header, "203.0.113.9")
	}

	h.ServeHTTP(httptest.NewRecorder(), req)

	if got != want {
		t.Errorf("RemoteAddr = %q, want the connection address %q", got, want)
	}
}

// It swaps the global TracerProvider, so it cannot run in parallel.
//
//nolint:paralleltest // the global TracerProvider is shared state.
func TestNew_TracesRoutePattern(t *testing.T) {
	recorder := tracetest.NewSpanRecorder()
	previous := otel.GetTracerProvider()

	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder)))
	t.Cleanup(func() { otel.SetTracerProvider(previous) })

	seasons := chi.NewRouter()
	seasons.Get("/{seasonID}", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })

	noop := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})
	guard := func(next http.Handler) http.Handler { return next }

	h := router.New(slog.New(slog.NewTextHandler(io.Discard, nil)), router.Routes{
		Admin: noop, AdminAuth: noop, AdminGuard: guard, Competitions: noop, Seasons: seasons,
		Stadiums: noop, Matches: noop, Teams: noop, Players: noop,
	})

	for _, target := range []string{"/api/seasons/285023", "/api/seasons/255711", "/healthz"} {
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, nil))
	}

	spans := recorder.Ended()
	if len(spans) != 2 {
		t.Fatalf("got %d spans, want 2 (the health probe is not traced)", len(spans))
	}

	for _, span := range spans {
		if want := "GET /api/seasons/{seasonID}"; span.Name() != want {
			t.Errorf("span name = %q, want %q", span.Name(), want)
		}
	}
}

func TestNew_EventsStream(t *testing.T) {
	t.Parallel()

	var hasDeadline, otherHasDeadline bool

	var flushErr error

	probe := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, deadline := r.Context().Deadline()

		if r.URL.Path == "/api/admin/events" {
			hasDeadline = deadline
			flushErr = http.NewResponseController(w).Flush()

			return
		}

		otherHasDeadline = deadline
	})
	open := func(next http.Handler) http.Handler { return next }

	h := router.New(slog.New(slog.NewTextHandler(io.Discard, nil)), router.Routes{
		Admin: probe, AdminAuth: probe, AdminGuard: open, Competitions: probe, Seasons: probe,
		Stadiums: probe, Matches: probe, Teams: probe, Players: probe,
	})

	for _, target := range []string{"/api/admin/events", "/api/admin/flags"} {
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, nil))
	}

	if hasDeadline {
		t.Error("the events stream has a request deadline, it would be cut after the timeout")
	}

	if !otherHasDeadline {
		t.Error("the other admin routes lost their request timeout")
	}

	if flushErr != nil {
		t.Errorf("the response writer behind the middleware cannot flush: %v", flushErr)
	}
}
