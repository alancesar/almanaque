package admin

import (
	"context"
	"fmt"
	"net/http"

	"fifa-dataset/internal/handler"
	"fifa-dataset/pkg/football"

	"github.com/go-chi/chi/v5"
)

type (
	// AvailableCompetitionLister is the usecase behind the available FIFA
	// competitions listing.
	AvailableCompetitionLister interface {
		Execute(ctx context.Context) ([]football.AvailableCompetition, error)
	}

	// IngestionRequester is the usecase that enqueues a competition ingestion
	// command.
	IngestionRequester interface {
		Execute(ctx context.Context, competitionID uint) error
	}

	// Handler serves the admin endpoints.
	Handler struct {
		responder    *handler.Responder
		competitions AvailableCompetitionLister
		requester    IngestionRequester
	}

	ingestionResponse struct {
		CompetitionID uint   `json:"competition_id"`
		Status        string `json:"status"`
	}
)

// NewHandler returns a Handler backed by the given usecases.
func NewHandler(
	responder *handler.Responder,
	competitions AvailableCompetitionLister,
	requester IngestionRequester,
) *Handler {
	return &Handler{
		responder:    responder,
		competitions: competitions,
		requester:    requester,
	}
}

// Routes returns the admin routes, to be mounted at /admin.
func (h Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/competitions", h.ListCompetitions)
	r.Post("/competitions/{competitionID}/ingest", h.IngestCompetition)

	return r
}

// ListCompetitions serves FIFA's field-football competitions enriched with
// their local ingestion status.
func (h Handler) ListCompetitions(w http.ResponseWriter, r *http.Request) {
	competitions, err := h.competitions.Execute(r.Context())
	handler.RespondList(h.responder, w, r, competitions, err)
}

// IngestCompetition enqueues an ingestion command for competitionID.
func (h Handler) IngestCompetition(w http.ResponseWriter, r *http.Request) {
	competitionID, err := handler.URLUint(r, "competitionID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	if competitionID == 0 {
		h.responder.Error(w, r, fmt.Errorf("%w: competitionID must be greater than zero", handler.ErrInvalidParam))
		return
	}

	err = h.requester.Execute(r.Context(), competitionID)
	h.responder.RespondStatus(w, r, http.StatusAccepted, ingestionResponse{
		CompetitionID: competitionID,
		Status:        "queued",
	}, err)
}
