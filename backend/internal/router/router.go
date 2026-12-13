// Package router assembles the HTTP API: the middleware stack and the mount
// point of every resource handler.
package router

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
)

const (
	requestTimeout = 30 * time.Second
)

type (
	// Routes are the resource handlers the API serves, each mounted at its
	// own path.
	Routes struct {
		// Admin holds the admin endpoints, served behind AdminGuard; AdminAuth
		// holds the login routes, the only ones under /api/admin it leaves open.
		Admin        http.Handler
		AdminAuth    http.Handler
		AdminGuard   func(http.Handler) http.Handler
		Competitions http.Handler
		Seasons      http.Handler
		Stadiums     http.Handler
		Matches      http.Handler
		Teams        http.Handler
		Players      http.Handler
	}
)

// New returns the API handler: JSON responses, panics recovered into 500s,
// one log line per request, and every resource mounted under /api.
func New(logger *slog.Logger, routes Routes) http.Handler {
	r := chi.NewRouter()
	r.Use(
		middleware.RequestID,
		middleware.RealIP,
		requestLogger(logger),
		middleware.Recoverer,
		middleware.Timeout(requestTimeout),
		render.SetContentType(render.ContentTypeJSON),
	)

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	r.Route("/api", func(api chi.Router) {
		api.Route("/admin", func(admin chi.Router) {
			admin.Mount("/auth", routes.AdminAuth)
			admin.Group(func(guarded chi.Router) {
				guarded.Use(routes.AdminGuard)
				guarded.Mount("/", routes.Admin)
			})
		})
		api.Mount("/competitions", routes.Competitions)
		api.Mount("/seasons", routes.Seasons)
		api.Mount("/stadiums", routes.Stadiums)
		api.Mount("/matches", routes.Matches)
		api.Mount("/teams", routes.Teams)
		api.Mount("/players", routes.Players)
	})

	return r
}

func requestLogger(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)

			next.ServeHTTP(ww, r)

			status := ww.Status()
			if status == 0 {
				status = http.StatusOK
			}

			logger.InfoContext(r.Context(), "request",
				"method", r.Method,
				"path", r.URL.Path,
				"status", status,
				"duration", time.Since(start),
				"request_id", middleware.GetReqID(r.Context()),
			)
		})
	}
}
