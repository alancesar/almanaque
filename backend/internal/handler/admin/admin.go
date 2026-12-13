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

	// SeasonStatsLister is the usecase behind the per-season statistics state.
	SeasonStatsLister interface {
		Execute(ctx context.Context) ([]football.SeasonStatsStatus, error)
	}

	// SeasonStatsRequester is the usecase that queues the recompute of one
	// season's statistics.
	SeasonStatsRequester interface {
		Execute(ctx context.Context, seasonID uint, force bool) (football.JobRun, error)
	}

	// AllSeasonStatsRequester is the usecase that queues the recompute of every
	// season's statistics.
	AllSeasonStatsRequester interface {
		Execute(ctx context.Context, force bool) (football.SeasonStatsRequest, error)
	}

	// SeasonStats groups the usecases behind the season statistics endpoints.
	SeasonStats struct {
		Lister       SeasonStatsLister
		Requester    SeasonStatsRequester
		AllRequester AllSeasonStatsRequester
	}

	// Handler serves the admin endpoints.
	Handler struct {
		responder    *handler.Responder
		competitions AvailableCompetitionLister
		requester    IngestionRequester
		stats        SeasonStats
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
	stats SeasonStats,
) *Handler {
	return &Handler{
		responder:    responder,
		competitions: competitions,
		requester:    requester,
		stats:        stats,
	}
}

// Routes returns the admin routes, to be mounted at /admin.
func (h Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/competitions", h.ListCompetitions)
	r.Post("/competitions/{competitionID}/ingest", h.IngestCompetition)
	r.Get("/seasons/stats", h.ListSeasonStats)
	r.Post("/seasons/stats/recompute", h.RecomputeAllSeasonStats)
	r.Post("/seasons/{seasonID}/stats/recompute", h.RecomputeSeasonStats)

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

// ListSeasonStats serves every season with the state of its statistics and its
// last recompute run.
func (h Handler) ListSeasonStats(w http.ResponseWriter, r *http.Request) {
	seasons, err := h.stats.Lister.Execute(r.Context())
	handler.RespondList(h.responder, w, r, seasons, err)
}

// RecomputeSeasonStats queues the recompute of seasonID's statistics; the
// force query parameter recomputes everything derivable.
func (h Handler) RecomputeSeasonStats(w http.ResponseWriter, r *http.Request) {
	seasonID, err := handler.URLUint(r, "seasonID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	if seasonID == 0 {
		h.responder.Error(w, r, fmt.Errorf("%w: seasonID must be greater than zero", handler.ErrInvalidParam))
		return
	}

	force, err := handler.QueryBool(r, "force")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	run, err := h.stats.Requester.Execute(r.Context(), seasonID, force)
	h.responder.RespondStatus(w, r, http.StatusAccepted, run, err)
}

// RecomputeAllSeasonStats queues the recompute of every season's statistics,
// skipping the ones that already have a run active.
func (h Handler) RecomputeAllSeasonStats(w http.ResponseWriter, r *http.Request) {
	force, err := handler.QueryBool(r, "force")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	request, err := h.stats.AllRequester.Execute(r.Context(), force)
	h.responder.RespondStatus(w, r, http.StatusAccepted, request, err)
}
