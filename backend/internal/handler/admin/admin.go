package admin

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"almanaque/internal/adminevents"
	"almanaque/internal/handler"
	"almanaque/pkg/featureflag"
	"almanaque/pkg/job"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
)

const (
	// pingInterval keeps the events stream from looking idle to the proxies.
	pingInterval = 25 * time.Second

	// maxBodyBytes caps a request body; the admin bodies are a few bytes.
	maxBodyBytes = 1 << 10

	// maxCSVBytes caps a CSV, the largest of which has 2 MB. web/default.conf.template
	// has the same limit.
	maxCSVBytes = 10 << 20
)

type (
	// AvailableCompetitionLister is the usecase behind the available FIFA
	// competitions listing.
	AvailableCompetitionLister interface {
		Execute(ctx context.Context) ([]job.AvailableCompetition, error)
	}

	// IngestionRequester is the usecase that enqueues a competition ingestion
	// command.
	IngestionRequester interface {
		Execute(ctx context.Context, competitionID uint) (job.Run, error)
	}

	// IngestionGetter is the usecase behind the latest ingestion run of a
	// competition.
	IngestionGetter interface {
		Execute(ctx context.Context, competitionID uint) (job.IngestionRun, error)
	}

	// SeasonStatsLister is the usecase behind the per-season statistics state.
	SeasonStatsLister interface {
		Execute(ctx context.Context) ([]job.SeasonStatsStatus, error)
	}

	// SeasonStatsRequester is the usecase that queues the recompute of one
	// season's statistics.
	SeasonStatsRequester interface {
		Execute(ctx context.Context, seasonID uint, force bool) (job.Run, error)
	}

	// AllSeasonStatsRequester is the usecase that queues the recompute of every
	// season's statistics.
	AllSeasonStatsRequester interface {
		Execute(ctx context.Context, force bool) (job.SeasonStatsRequest, error)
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
		Execute(ctx context.Context, seasonID uint) (job.SeasonStadiumPhotos, error)
	}

	// StadiumPhotosRequester is the usecase that queues the download of a
	// season's stadium photos, or of one stadium's when stadiumID is not zero.
	StadiumPhotosRequester interface {
		Execute(ctx context.Context, seasonID, stadiumID uint) (job.Run, error)
	}

	// StadiumsImporter is the usecase that stores the stadiums of a CSV and queues
	// the download of their photos.
	StadiumsImporter interface {
		Execute(ctx context.Context, file io.Reader) (job.StadiumsImport, error)
	}

	// StadiumPhotos groups the usecases behind the stadium endpoints.
	StadiumPhotos struct {
		Lister    StadiumPhotosLister
		Requester StadiumPhotosRequester
		Importer  StadiumsImporter
	}

	// PlayerNamesImporter is the usecase that stores the names of a CSV.
	PlayerNamesImporter interface {
		Execute(ctx context.Context, file io.Reader) (job.PlayerNamesImport, error)
	}

	// PlayerPhotosGetter is the usecase behind the state of the player photos.
	PlayerPhotosGetter interface {
		Execute(ctx context.Context) (job.PlayerPhotosStatus, error)
	}

	// PlayerPhotosImporter is the usecase that stores the photo sources of a CSV
	// and queues their download.
	PlayerPhotosImporter interface {
		Execute(ctx context.Context, file io.Reader) (job.PlayerPhotosImport, error)
	}

	// PlayerPhotosRequester is the usecase that queues the download of the photos
	// not stored yet.
	PlayerPhotosRequester interface {
		Execute(ctx context.Context) (job.Run, error)
	}

	// PlayerPhotos groups the usecases behind the player photo endpoints.
	PlayerPhotos struct {
		Getter    PlayerPhotosGetter
		Importer  PlayerPhotosImporter
		Requester PlayerPhotosRequester
	}

	// BroadcastsLister is the usecase behind what is stored of a season's
	// broadcasts and its last refresh run.
	BroadcastsLister interface {
		Execute(ctx context.Context, seasonID uint) (job.SeasonBroadcasts, error)
	}

	// BroadcastsRequester is the usecase that queues the refresh of a season's
	// broadcasts.
	BroadcastsRequester interface {
		Execute(ctx context.Context, seasonID uint) (job.Run, error)
	}

	// BroadcastCountriesLister is the usecase behind the countries whose
	// broadcasts are fetched.
	BroadcastCountriesLister interface {
		Execute(ctx context.Context) ([]job.BroadcastCountry, error)
	}

	// BroadcastCountryAdder is the usecase that adds a country to that list.
	BroadcastCountryAdder interface {
		Execute(ctx context.Context, countryCode string) error
	}

	// BroadcastCountryRemover is the usecase that takes a country off that list.
	BroadcastCountryRemover interface {
		Execute(ctx context.Context, countryCode string) error
	}

	// Broadcasts groups the usecases behind the broadcasts endpoints.
	Broadcasts struct {
		Lister    BroadcastsLister
		Requester BroadcastsRequester
		Countries BroadcastCountriesLister
		Adder     BroadcastCountryAdder
		Remover   BroadcastCountryRemover
	}

	// SubstitutionReviewsLister is the usecase behind the substitutions waiting
	// for the admin to name a player.
	SubstitutionReviewsLister interface {
		Execute(ctx context.Context) ([]job.SubstitutionReview, error)
	}

	// SubstitutionReviewResolver is the usecase that names the missing player
	// of a substitution in review.
	SubstitutionReviewResolver interface {
		Execute(ctx context.Context, matchID, teamID, sequence, playerID uint) error
	}

	// SubstitutionReviews groups the usecases behind the substitution review
	// endpoints.
	SubstitutionReviews struct {
		Lister   SubstitutionReviewsLister
		Resolver SubstitutionReviewResolver
	}

	// FailedEventsLister is the usecase behind the events parked after their
	// retries ran out.
	FailedEventsLister interface {
		Execute(ctx context.Context) (job.FailedEvents, error)
	}

	// FailedEventRepublisher is the usecase that sends a parked event back to
	// the consumer it failed in.
	FailedEventRepublisher interface {
		Execute(ctx context.Context, eventID, handler string) error
	}

	// FailedEventDiscarder is the usecase that drops a parked event.
	FailedEventDiscarder interface {
		Execute(ctx context.Context, eventID, handler string) error
	}

	// FailedEvents groups the usecases behind the failed event endpoints.
	FailedEvents struct {
		Lister      FailedEventsLister
		Republisher FailedEventRepublisher
		Discarder   FailedEventDiscarder
	}

	// TeamRankingsGetter is the usecase behind the state of the stored world
	// rankings.
	TeamRankingsGetter interface {
		Execute(ctx context.Context) (job.TeamRankingsStatus, error)
	}

	// TeamRankingsRequester is the usecase that queues a refresh of the world
	// rankings.
	TeamRankingsRequester interface {
		Execute(ctx context.Context) (job.Run, error)
	}

	// TeamRankings groups the usecases behind the world ranking endpoints.
	TeamRankings struct {
		Getter    TeamRankingsGetter
		Requester TeamRankingsRequester
	}

	// FeatureFlagLister is the usecase behind the feature flags listing.
	FeatureFlagLister interface {
		Execute(ctx context.Context) ([]featureflag.FeatureFlag, error)
	}

	// FeatureFlagSetter is the usecase that turns a feature flag on or off.
	FeatureFlagSetter interface {
		Execute(ctx context.Context, name string, enabled bool) (featureflag.FeatureFlag, error)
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
		playerNames  PlayerNamesImporter
		playerPhotos PlayerPhotos
		rankings     TeamRankings
		flags        FeatureFlags
		broadcasts   Broadcasts
		reviews      SubstitutionReviews
		failed       FailedEvents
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

// WithBroadcasts returns a Handler that also serves the broadcasts endpoints.
func (h Handler) WithBroadcasts(broadcasts Broadcasts) *Handler {
	h.broadcasts = broadcasts

	return &h
}

// WithPlayerNames returns a Handler that also takes the names of the players.
func (h Handler) WithPlayerNames(names PlayerNamesImporter) *Handler {
	h.playerNames = names

	return &h
}

// WithPlayerPhotos returns a Handler that also serves the player photo endpoints.
func (h Handler) WithPlayerPhotos(photos PlayerPhotos) *Handler {
	h.playerPhotos = photos

	return &h
}

// WithSubstitutionReviews returns a Handler that also serves the substitution
// review endpoints.
func (h Handler) WithSubstitutionReviews(reviews SubstitutionReviews) *Handler {
	h.reviews = reviews

	return &h
}

// WithFailedEvents returns a Handler that also serves the failed event
// endpoints.
func (h Handler) WithFailedEvents(failed FailedEvents) *Handler {
	h.failed = failed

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
	r.Put("/stadiums", h.ImportStadiums)
	if h.playerNames != nil {
		r.Put("/players", h.ImportPlayerNames)
	}
	if h.playerPhotos.Getter != nil {
		r.Get("/player-photos", h.GetPlayerPhotos)
		r.Put("/player-photos", h.ImportPlayerPhotos)
		r.Post("/player-photos/download", h.DownloadPlayerPhotos)
	}
	if h.broadcasts.Lister != nil {
		r.Get("/broadcast-countries", h.ListBroadcastCountries)
		r.Put("/broadcast-countries/{countryCode}", h.AddBroadcastCountry)
		r.Delete("/broadcast-countries/{countryCode}", h.RemoveBroadcastCountry)
		r.Get("/seasons/{seasonID}/broadcasts", h.ListSeasonBroadcasts)
		r.Post("/seasons/{seasonID}/broadcasts/refresh", h.RefreshSeasonBroadcasts)
	}
	if h.reviews.Lister != nil {
		r.Get("/substitution-reviews", h.ListSubstitutionReviews)
		r.Put("/substitution-reviews/{matchID}/{teamID}/{sequence}", h.ResolveSubstitutionReview)
	}
	if h.failed.Lister != nil {
		r.Get("/failed-events", h.ListFailedEvents)
		r.Post("/failed-events/{eventID}/republish", h.RepublishFailedEvent)
		r.Delete("/failed-events/{eventID}", h.DiscardFailedEvent)
	}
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

// ImportStadiums stores the stadiums of the CSV in the request body and queues the
// download of their photos. A file with anything wrong answers 400 and changes
// nothing; a stadium photos run still active answers 409.
func (h Handler) ImportStadiums(w http.ResponseWriter, r *http.Request) {
	result, err := h.photos.Importer.Execute(r.Context(), http.MaxBytesReader(w, r.Body, maxCSVBytes))
	h.responder.RespondStatus(w, r, http.StatusAccepted, result, err)
}

// ImportPlayerNames stores the names of the CSV in the request body. A file with
// anything wrong answers 400 and changes nothing.
func (h Handler) ImportPlayerNames(w http.ResponseWriter, r *http.Request) {
	result, err := h.playerNames.Execute(r.Context(), http.MaxBytesReader(w, r.Body, maxCSVBytes))
	h.responder.Respond(w, r, result, err)
}

// GetPlayerPhotos serves how many players have a photo and where from, the
// downloads that failed and the last download run.
func (h Handler) GetPlayerPhotos(w http.ResponseWriter, r *http.Request) {
	status, err := h.playerPhotos.Getter.Execute(r.Context())
	h.responder.Respond(w, r, status, err)
}

// ImportPlayerPhotos stores the photo sources of the CSV in the request body and
// queues their download. A file with anything wrong answers 400 and changes
// nothing; a player photos run still active answers 409.
func (h Handler) ImportPlayerPhotos(w http.ResponseWriter, r *http.Request) {
	result, err := h.playerPhotos.Importer.Execute(r.Context(), http.MaxBytesReader(w, r.Body, maxCSVBytes))
	h.responder.RespondStatus(w, r, http.StatusAccepted, result, err)
}

// DownloadPlayerPhotos queues the download of the photos not stored yet; a player
// photos run still active answers 409.
func (h Handler) DownloadPlayerPhotos(w http.ResponseWriter, r *http.Request) {
	run, err := h.playerPhotos.Requester.Execute(r.Context())
	h.responder.RespondStatus(w, r, http.StatusAccepted, run, err)
}

// ListBroadcastCountries serves the countries whose broadcasts are fetched.
func (h Handler) ListBroadcastCountries(w http.ResponseWriter, r *http.Request) {
	countries, err := h.broadcasts.Countries.Execute(r.Context())
	handler.RespondList(h.responder, w, r, countries, err)
}

// AddBroadcastCountry adds the country in the URL to the list; a code that is
// not three letters answers 400. Adding one already there changes nothing.
func (h Handler) AddBroadcastCountry(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "countryCode")

	err := h.broadcasts.Adder.Execute(r.Context(), code)
	h.responder.Respond(w, r, struct {
		CountryCode string `json:"country_code"`
	}{strings.ToUpper(code)}, err)
}

// RemoveBroadcastCountry takes the country in the URL off the list, keeping the
// broadcasts already stored; one not on the list answers 404.
func (h Handler) RemoveBroadcastCountry(w http.ResponseWriter, r *http.Request) {
	if err := h.broadcasts.Remover.Execute(r.Context(), chi.URLParam(r, "countryCode")); err != nil {
		h.responder.Error(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// ListSeasonBroadcasts serves what is stored of seasonID's broadcasts per
// country and the last refresh run.
func (h Handler) ListSeasonBroadcasts(w http.ResponseWriter, r *http.Request) {
	seasonID, err := h.seasonID(r)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	broadcasts, err := h.broadcasts.Lister.Execute(r.Context(), seasonID)
	h.responder.Respond(w, r, broadcasts, err)
}

// RefreshSeasonBroadcasts queues the refresh of seasonID's broadcasts; a run
// still active for the season answers 409.
func (h Handler) RefreshSeasonBroadcasts(w http.ResponseWriter, r *http.Request) {
	seasonID, err := h.seasonID(r)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	run, err := h.broadcasts.Requester.Execute(r.Context(), seasonID)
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

// ListSubstitutionReviews serves the substitutions FIFA sent without one of
// their players, each with the squad players that can fill the gap.
func (h Handler) ListSubstitutionReviews(w http.ResponseWriter, r *http.Request) {
	reviews, err := h.reviews.Lister.Execute(r.Context())
	handler.RespondList(h.responder, w, r, reviews, err)
}

// ResolveSubstitutionReview names the player_id of the request body as the
// missing player of the substitution in the URL; a review that does not exist
// answers 404 and a player outside its candidates 400.
func (h Handler) ResolveSubstitutionReview(w http.ResponseWriter, r *http.Request) {
	var body struct {
		PlayerID uint `json:"player_id"`
	}

	if err := render.DecodeJSON(http.MaxBytesReader(w, r.Body, maxBodyBytes), &body); err != nil || body.PlayerID == 0 {
		h.responder.Error(w, r, fmt.Errorf("%w: body must be {\"player_id\": number}", handler.ErrInvalidParam))
		return
	}

	ids := make([]uint, 0, 3)

	for _, name := range []string{"matchID", "teamID", "sequence"} {
		id, err := handler.URLUint(r, name)
		if err != nil {
			h.responder.Error(w, r, err)
			return
		}

		ids = append(ids, id)
	}

	err := h.reviews.Resolver.Execute(r.Context(), ids[0], ids[1], ids[2], body.PlayerID)
	h.responder.Respond(w, r, struct {
		PlayerID uint `json:"player_id"`
	}{body.PlayerID}, err)
}

// ListFailedEvents serves the newest events parked after their retries ran out
// and how many there are in all.
func (h Handler) ListFailedEvents(w http.ResponseWriter, r *http.Request) {
	events, err := h.failed.Lister.Execute(r.Context())
	h.responder.Respond(w, r, events, err)
}

// RepublishFailedEvent sends the parked event in the URL back to the consumer
// named by the handler query parameter; one that is not parked answers 404.
func (h Handler) RepublishFailedEvent(w http.ResponseWriter, r *http.Request) {
	if err := h.failed.Republisher.Execute(r.Context(), chi.URLParam(r, "eventID"), r.URL.Query().Get("handler")); err != nil {
		h.responder.Error(w, r, err)
		return
	}

	w.WriteHeader(http.StatusAccepted)
}

// DiscardFailedEvent drops the parked event in the URL, identified like in
// RepublishFailedEvent; one that is not parked answers 404.
func (h Handler) DiscardFailedEvent(w http.ResponseWriter, r *http.Request) {
	if err := h.failed.Discarder.Execute(r.Context(), chi.URLParam(r, "eventID"), r.URL.Query().Get("handler")); err != nil {
		h.responder.Error(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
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
