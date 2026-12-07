// Package competition serves the competition endpoints: the list of
// competitions and each competition's editions.
package competition

import (
	"context"
	"net/http"

	"fifa-dataset/internal/handler"
	"fifa-dataset/pkg/football"

	"github.com/go-chi/chi/v5"
)

type (
	// Lister is the usecase behind the competition list.
	Lister interface {
		Execute(ctx context.Context) ([]football.CompetitionSummary, error)
	}

	// SeasonLister is the usecase behind a competition's editions.
	SeasonLister interface {
		Execute(ctx context.Context, competitionID uint) ([]football.SeasonSummary, error)
	}

	// Handler serves the competition endpoints.
	Handler struct {
		responder    *handler.Responder
		competitions Lister
		seasons      SeasonLister
	}
)

// NewHandler returns a Handler backed by the given usecases.
func NewHandler(responder *handler.Responder, competitions Lister, seasons SeasonLister) *Handler {
	return &Handler{
		responder:    responder,
		competitions: competitions,
		seasons:      seasons,
	}
}

// Routes returns the competition routes, to be mounted at /competitions.
func (h Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.List)
	r.Get("/{competitionID}/seasons", h.ListSeasons)

	return r
}

// List serves every competition with its edition, match and goal counts.
func (h Handler) List(w http.ResponseWriter, r *http.Request) {
	competitions, err := h.competitions.Execute(r.Context())
	handler.RespondList(h.responder, w, r, competitions, err)
}

// ListSeasons serves a competition's editions with champion and host.
func (h Handler) ListSeasons(w http.ResponseWriter, r *http.Request) {
	competitionID, err := handler.URLUint(r, "competitionID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	seasons, err := h.seasons.Execute(r.Context(), competitionID)
	handler.RespondList(h.responder, w, r, seasons, err)
}
