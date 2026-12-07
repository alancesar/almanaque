// Package team serves the team endpoints: a team's record and its squad in
// one edition.
package team

import (
	"context"
	"net/http"

	"fifa-dataset/internal/handler"
	"fifa-dataset/pkg/football"

	"github.com/go-chi/chi/v5"
)

type (
	// Getter is the usecase behind a team record.
	Getter interface {
		Execute(ctx context.Context, teamID uint) (football.Team, error)
	}

	// SquadGetter is the usecase behind a team's squad in a season.
	SquadGetter interface {
		Execute(ctx context.Context, teamID, seasonID uint) (football.Squad, error)
	}

	// Handler serves the team endpoints.
	Handler struct {
		responder *handler.Responder
		team      Getter
		squad     SquadGetter
	}
)

// NewHandler returns a Handler backed by the given usecases.
func NewHandler(responder *handler.Responder, team Getter, squad SquadGetter) *Handler {
	return &Handler{
		responder: responder,
		team:      team,
		squad:     squad,
	}
}

// Routes returns the team routes, to be mounted at /teams.
func (h Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/{teamID}", h.Get)
	r.Get("/{teamID}/seasons/{seasonID}/squad", h.Squad)

	return r
}

// Get serves a team record.
func (h Handler) Get(w http.ResponseWriter, r *http.Request) {
	teamID, err := handler.URLUint(r, "teamID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	t, err := h.team.Execute(r.Context(), teamID)
	h.responder.Respond(w, r, t, err)
}

// Squad serves a team's squad in a season.
func (h Handler) Squad(w http.ResponseWriter, r *http.Request) {
	teamID, err := handler.URLUint(r, "teamID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	seasonID, err := handler.URLUint(r, "seasonID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	squad, err := h.squad.Execute(r.Context(), teamID, seasonID)
	h.responder.Respond(w, r, squad, err)
}
