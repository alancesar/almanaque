package admin

import (
	"context"
	"fmt"
	"net/http"

	"fifa-dataset/internal/handler"
	"fifa-dataset/pkg/football"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
)

const (
	// maxBodyBytes caps a request body; the admin bodies are a few bytes.
	maxBodyBytes = 1 << 10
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
		Execute(ctx context.Context, competitionID uint) (football.JobRun, error)
	}

	// IngestionGetter is the usecase behind the latest ingestion run of a
	// competition.
	IngestionGetter interface {
		Execute(ctx context.Context, competitionID uint) (football.IngestionRun, error)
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

	// FeatureFlagLister is the usecase behind the feature flags listing.
	FeatureFlagLister interface {
		Execute(ctx context.Context) ([]football.FeatureFlag, error)
	}

	// FeatureFlagSetter is the usecase that turns a feature flag on or off.
	FeatureFlagSetter interface {
		Execute(ctx context.Context, name string, enabled bool) (football.FeatureFlag, error)
	}

	// FeatureFlags groups the usecases behind the feature flag endpoints.
	FeatureFlags struct {
		Lister FeatureFlagLister
		Setter FeatureFlagSetter
	}

	// Handler serves the admin endpoints.
	Handler struct {
		responder    *handler.Responder
		competitions AvailableCompetitionLister
		requester    IngestionRequester
		ingestion    IngestionGetter
		stats        SeasonStats
		flags        FeatureFlags
	}
)

// NewHandler returns a Handler backed by the given usecases.
func NewHandler(
	responder *handler.Responder,
	competitions AvailableCompetitionLister,
	requester IngestionRequester,
	ingestion IngestionGetter,
	stats SeasonStats,
	flags FeatureFlags,
) *Handler {
	return &Handler{
		responder:    responder,
		competitions: competitions,
		requester:    requester,
		ingestion:    ingestion,
		stats:        stats,
		flags:        flags,
	}
}

// Routes returns the admin routes, to be mounted at /admin.
func (h Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/competitions", h.ListCompetitions)
	r.Post("/competitions/{competitionID}/ingest", h.IngestCompetition)
	r.Get("/competitions/{competitionID}/ingestion", h.GetIngestion)
	r.Get("/seasons/stats", h.ListSeasonStats)
	r.Post("/seasons/stats/recompute", h.RecomputeAllSeasonStats)
	r.Post("/seasons/{seasonID}/stats/recompute", h.RecomputeSeasonStats)
	r.Get("/flags", h.ListFeatureFlags)
	r.Put("/flags/{name}", h.SetFeatureFlag)

	return r
}

// ListCompetitions serves FIFA's field-football competitions enriched with
// their local ingestion status.
func (h Handler) ListCompetitions(w http.ResponseWriter, r *http.Request) {
	competitions, err := h.competitions.Execute(r.Context())
	handler.RespondList(h.responder, w, r, competitions, err)
}

// IngestCompetition records a queued ingestion run for competitionID and
// enqueues its command; a competition with a run still active answers 409.
func (h Handler) IngestCompetition(w http.ResponseWriter, r *http.Request) {
	competitionID, err := h.competitionID(r)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	run, err := h.requester.Execute(r.Context(), competitionID)
	h.responder.RespondStatus(w, r, http.StatusAccepted, run, err)
}

// GetIngestion serves the latest ingestion run of competitionID with the steps
// of each season.
func (h Handler) GetIngestion(w http.ResponseWriter, r *http.Request) {
	competitionID, err := h.competitionID(r)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	run, err := h.ingestion.Execute(r.Context(), competitionID)
	h.responder.Respond(w, r, run, err)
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

// ListFeatureFlags serves every feature flag with its state.
func (h Handler) ListFeatureFlags(w http.ResponseWriter, r *http.Request) {
	flags, err := h.flags.Lister.Execute(r.Context())
	handler.RespondList(h.responder, w, r, flags, err)
}

// SetFeatureFlag turns the named flag on or off from the enabled field of the
// request body; a flag that does not exist answers 404.
func (h Handler) SetFeatureFlag(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Enabled *bool `json:"enabled"`
	}

	if err := render.DecodeJSON(http.MaxBytesReader(w, r.Body, maxBodyBytes), &body); err != nil || body.Enabled == nil {
		h.responder.Error(w, r, fmt.Errorf("%w: body must be {\"enabled\": boolean}", handler.ErrInvalidParam))
		return
	}

	flag, err := h.flags.Setter.Execute(r.Context(), chi.URLParam(r, "name"), *body.Enabled)
	h.responder.Respond(w, r, flag, err)
}

func (Handler) competitionID(r *http.Request) (uint, error) {
	competitionID, err := handler.URLUint(r, "competitionID")
	if err != nil {
		return 0, err
	}

	if competitionID == 0 {
		return 0, fmt.Errorf("%w: competitionID must be greater than zero", handler.ErrInvalidParam)
	}

	return competitionID, nil
}
