// Package match serves the endpoints of a single match: its record, its
// lineups and events, and its timeline.
package match

import (
	"context"
	"net/http"

	"almanaque/internal/handler"
	"almanaque/pkg/football"

	"github.com/go-chi/chi/v5"
)

type (
	// Getter is the usecase behind a match record.
	Getter interface {
		Execute(ctx context.Context, matchID uint) (football.Match, error)
	}

	// DetailsGetter is the usecase behind a match's lineups and events.
	DetailsGetter interface {
		Execute(ctx context.Context, matchID uint) (football.MatchDetails, error)
	}

	// TimelineGetter is the usecase behind a match's penalties and assists.
	TimelineGetter interface {
		Execute(ctx context.Context, matchID uint) (football.MatchTimeline, error)
	}

	// StatisticsGetter is the usecase behind a match's advanced statistics and
	// power ranking.
	StatisticsGetter interface {
		Execute(ctx context.Context, matchID uint) (football.MatchStatistics, error)
	}

	// BroadcastsGetter is the usecase behind where to watch a match in a country
	// (an empty country is the default one).
	BroadcastsGetter interface {
		Execute(ctx context.Context, matchID uint, countryCode string) ([]football.Broadcast, error)
	}

	// Handler serves the match endpoints.
	Handler struct {
		responder  *handler.Responder
		visibility handler.SeasonVisibility
		match      Getter
		details    DetailsGetter
		timeline   TimelineGetter
		statistics StatisticsGetter
		broadcasts BroadcastsGetter
	}
)

// NewHandler returns a Handler backed by the given usecases. A match record
// answers 404 when the visibility hides its season.
func NewHandler(
	responder *handler.Responder,
	visibility handler.SeasonVisibility,
	match Getter,
	details DetailsGetter,
	timeline TimelineGetter,
	statistics StatisticsGetter,
) *Handler {
	return &Handler{
		responder:  responder,
		visibility: visibility,
		match:      match,
		details:    details,
		timeline:   timeline,
		statistics: statistics,
	}
}

// WithBroadcasts returns a Handler that also serves where to watch a match.
func (h Handler) WithBroadcasts(broadcasts BroadcastsGetter) *Handler {
	h.broadcasts = broadcasts

	return &h
}

// Routes returns the match routes, to be mounted at /matches.
func (h Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/{matchID}", h.Get)
	r.Get("/{matchID}/details", h.Details)
	r.Get("/{matchID}/timeline", h.Timeline)
	r.Get("/{matchID}/statistics", h.Statistics)

	if h.broadcasts != nil {
		r.Get("/{matchID}/broadcasts", h.Broadcasts)
	}

	return r
}

// Get serves a match record.
func (h Handler) Get(w http.ResponseWriter, r *http.Request) {
	matchID, err := handler.URLUint(r, "matchID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	m, err := h.match.Execute(r.Context(), matchID)
	if err == nil {
		err = h.responder.CheckVisible(r.Context(), h.visibility, m.SeasonID)
	}

	h.responder.Respond(w, r, m, err)
}

// Details serves a match's lineups, goals, bookings and substitutions.
func (h Handler) Details(w http.ResponseWriter, r *http.Request) {
	matchID, err := handler.URLUint(r, "matchID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	details, err := h.details.Execute(r.Context(), matchID)
	h.responder.Respond(w, r, details, err)
}

// Timeline serves a match's penalties and assists.
func (h Handler) Timeline(w http.ResponseWriter, r *http.Request) {
	matchID, err := handler.URLUint(r, "matchID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	timeline, err := h.timeline.Execute(r.Context(), matchID)
	h.responder.Respond(w, r, timeline, err)
}

// Statistics serves a match's advanced statistics and power ranking. A match
// of a hidden season answers 404, like the match record.
func (h Handler) Statistics(w http.ResponseWriter, r *http.Request) {
	matchID, err := handler.URLUint(r, "matchID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	m, err := h.match.Execute(r.Context(), matchID)
	if err == nil {
		err = h.responder.CheckVisible(r.Context(), h.visibility, m.SeasonID)
	}

	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	statistics, err := h.statistics.Execute(r.Context(), matchID)
	h.responder.Respond(w, r, statistics, err)
}

// Broadcasts serves the channels that show a match in the country of the
// country query parameter (Brazil when absent). A country that is not
// configured answers 400, and a match of a hidden season 404.
func (h Handler) Broadcasts(w http.ResponseWriter, r *http.Request) {
	matchID, err := handler.URLUint(r, "matchID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	m, err := h.match.Execute(r.Context(), matchID)
	if err == nil {
		err = h.responder.CheckVisible(r.Context(), h.visibility, m.SeasonID)
	}

	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	broadcasts, err := h.broadcasts.Execute(r.Context(), matchID, r.URL.Query().Get("country"))
	handler.RespondList(h.responder, w, r, broadcasts, err)
}
