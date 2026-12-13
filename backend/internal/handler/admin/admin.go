package admin

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"fifa-dataset/internal/adminevents"
	"fifa-dataset/internal/handler"
	"fifa-dataset/pkg/football"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
)

const (
	// pingInterval keeps the events stream from looking idle to the proxies.
	pingInterval = 25 * time.Second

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

	// StadiumPhotosLister is the usecase behind the photo state of a season's
	// stadiums.
	StadiumPhotosLister interface {
		Execute(ctx context.Context, seasonID uint) (football.SeasonStadiumPhotos, error)
	}

	// StadiumPhotosRequester is the usecase that queues the download of a
	// season's stadium photos, or of one stadium's when stadiumID is not zero.
	StadiumPhotosRequester interface {
		Execute(ctx context.Context, seasonID, stadiumID uint) (football.JobRun, error)
	}

	// StadiumPhotos groups the usecases behind the stadium photo endpoints.
	StadiumPhotos struct {
		Lister    StadiumPhotosLister
		Requester StadiumPhotosRequester
	}

	// TeamRankingsGetter is the usecase behind the state of the stored world
	// rankings.
	TeamRankingsGetter interface {
		Execute(ctx context.Context) (football.TeamRankingsStatus, error)
	}

	// TeamRankingsRequester is the usecase that queues a refresh of the world
	// rankings.
	TeamRankingsRequester interface {
		Execute(ctx context.Context) (football.JobRun, error)
	}

	// TeamRankings groups the usecases behind the world ranking endpoints.
	TeamRankings struct {
		Getter    TeamRankingsGetter
		Requester TeamRankingsRequester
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

	// EventSource is what the events stream follows: it hands out a Subscription
	// per stream.
	EventSource interface {
		Subscribe() *adminevents.Subscription
	}

	// Handler serves the admin endpoints.
	Handler struct {
		responder    *handler.Responder
		competitions AvailableCompetitionLister
		requester    IngestionRequester
		ingestion    IngestionGetter
		stats        SeasonStats
		photos       StadiumPhotos
		rankings     TeamRankings
		flags        FeatureFlags
		events       EventSource
	}
)

// NewHandler returns a Handler backed by the given usecases.
func NewHandler(
	responder *handler.Responder,
	competitions AvailableCompetitionLister,
	requester IngestionRequester,
	ingestion IngestionGetter,
	stats SeasonStats,
	photos StadiumPhotos,
	rankings TeamRankings,
	flags FeatureFlags,
) *Handler {
	return &Handler{
		responder:    responder,
		competitions: competitions,
		requester:    requester,
		ingestion:    ingestion,
		stats:        stats,
		photos:       photos,
		rankings:     rankings,
		flags:        flags,
	}
}

// WithEvents returns a Handler that also serves the events stream, fed by events.
func (h Handler) WithEvents(events EventSource) *Handler {
	h.events = events

	return &h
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
	r.Get("/seasons/{seasonID}/stadium-photos", h.ListStadiumPhotos)
	r.Post("/seasons/{seasonID}/stadium-photos/download", h.DownloadStadiumPhotos)
	r.Post("/seasons/{seasonID}/stadium-photos/{stadiumID}/download", h.DownloadStadiumPhoto)
	r.Get("/rankings", h.GetTeamRankings)
	r.Post("/rankings/refresh", h.RefreshTeamRankings)
	if h.events != nil {
		r.Get("/events", h.Events)
	}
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

// ListStadiumPhotos serves the stadiums of seasonID's matches with the state of
// their photos and the last download run.
func (h Handler) ListStadiumPhotos(w http.ResponseWriter, r *http.Request) {
	seasonID, err := h.seasonID(r)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	photos, err := h.photos.Lister.Execute(r.Context(), seasonID)
	h.responder.Respond(w, r, photos, err)
}

// DownloadStadiumPhotos queues the download of the photos seasonID's stadiums
// are missing; any stadium photos run still active answers 409.
func (h Handler) DownloadStadiumPhotos(w http.ResponseWriter, r *http.Request) {
	seasonID, err := h.seasonID(r)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	run, err := h.photos.Requester.Execute(r.Context(), seasonID, 0)
	h.responder.RespondStatus(w, r, http.StatusAccepted, run, err)
}

// DownloadStadiumPhoto queues the download of one stadium's photo, retrying a
// failed one; any stadium photos run still active answers 409.
func (h Handler) DownloadStadiumPhoto(w http.ResponseWriter, r *http.Request) {
	seasonID, err := h.seasonID(r)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	stadiumID, err := handler.URLUint(r, "stadiumID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	if stadiumID == 0 {
		h.responder.Error(w, r, fmt.Errorf("%w: stadiumID must be greater than zero", handler.ErrInvalidParam))
		return
	}

	run, err := h.photos.Requester.Execute(r.Context(), seasonID, stadiumID)
	h.responder.RespondStatus(w, r, http.StatusAccepted, run, err)
}

// GetTeamRankings serves the latest stored publication of each gender and the
// last refresh run.
func (h Handler) GetTeamRankings(w http.ResponseWriter, r *http.Request) {
	status, err := h.rankings.Getter.Execute(r.Context())
	h.responder.Respond(w, r, status, err)
}

// RefreshTeamRankings queues a refresh of FIFA's world rankings; one still
// queued or running answers 409.
func (h Handler) RefreshTeamRankings(w http.ResponseWriter, r *http.Request) {
	run, err := h.rankings.Requester.Execute(r.Context())
	h.responder.RespondStatus(w, r, http.StatusAccepted, run, err)
}

// Events streams Server-Sent Events: an event "changed" with the topic ("job",
// "photos") each time the data behind that part of the admin changed. It carries
// no data, the client reads what it needs from the other endpoints; the pings
// keep proxies from closing an idle stream.
func (h Handler) Events(w http.ResponseWriter, r *http.Request) {
	header := w.Header()
	header.Set("Content-Type", "text/event-stream")
	header.Set("Cache-Control", "no-cache")
	header.Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	flusher := http.NewResponseController(w)
	if _, err := fmt.Fprint(w, ": connected\n\n"); err != nil || flusher.Flush() != nil {
		return
	}

	sub := h.events.Subscribe()
	defer sub.Close()

	ping := time.NewTicker(pingInterval)
	defer ping.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case <-ping.C:
			if _, err := fmt.Fprint(w, ": ping\n\n"); err != nil {
				return
			}
		case <-sub.Ready():
			for _, topic := range sub.Take() {
				if _, err := fmt.Fprintf(w, "event: changed\ndata: {\"topic\":%q}\n\n", topic); err != nil {
					return
				}
			}
		}

		if flusher.Flush() != nil {
			return
		}
	}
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

func (Handler) seasonID(r *http.Request) (uint, error) {
	seasonID, err := handler.URLUint(r, "seasonID")
	if err != nil {
		return 0, err
	}

	if seasonID == 0 {
		return 0, fmt.Errorf("%w: seasonID must be greater than zero", handler.ErrInvalidParam)
	}

	return seasonID, nil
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
