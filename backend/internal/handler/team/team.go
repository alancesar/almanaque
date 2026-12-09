// Package team serves the team endpoints: a team's record, its squad in one
// edition, and head-to-head history against another team.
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

	// HeadToHeadGetter is the usecase behind the historical matchup between
	// two teams.
	HeadToHeadGetter interface {
		Execute(ctx context.Context, filter football.HeadToHeadFilter) (football.HeadToHead, error)
	}

	// Handler serves the team endpoints.
	Handler struct {
		responder  *handler.Responder
		team       Getter
		squad      SquadGetter
		headToHead HeadToHeadGetter
	}
)

// NewHandler returns a Handler backed by the given usecases.
func NewHandler(responder *handler.Responder, team Getter, squad SquadGetter, headToHead HeadToHeadGetter) *Handler {
	return &Handler{
		responder:  responder,
		team:       team,
		squad:      squad,
		headToHead: headToHead,
	}
}

// Routes returns the team routes, to be mounted at /teams.
func (h Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/{teamID}", h.Get)
	r.Get("/{teamID}/seasons/{seasonID}/squad", h.Squad)
	r.Get("/{teamID}/head-to-head/{opponentID}", h.HeadToHead)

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

// HeadToHead serves the historical matchup record between two teams, optionally
// narrowed by competition_id and recent matches limit query parameters.
func (h Handler) HeadToHead(w http.ResponseWriter, r *http.Request) {
	filter, err := headToHeadFilterFromRequest(r)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h2h, err := h.headToHead.Execute(r.Context(), filter)
	h.responder.Respond(w, r, h2h, err)
}

func headToHeadFilterFromRequest(r *http.Request) (football.HeadToHeadFilter, error) {
	teamAID, err := handler.URLUint(r, "teamID")
	if err != nil {
		return football.HeadToHeadFilter{}, err
	}

	teamBID, err := handler.URLUint(r, "opponentID")
	if err != nil {
		return football.HeadToHeadFilter{}, err
	}

	filter := football.HeadToHeadFilter{
		TeamAID: teamAID,
		TeamBID: teamBID,
	}

	if filter.CompetitionID, err = handler.QueryUint(r, "competition_id"); err != nil {
		return football.HeadToHeadFilter{}, err
	}

	if filter.RecentLimit, err = handler.QueryUint(r, "limit"); err != nil {
		return football.HeadToHeadFilter{}, err
	}

	return filter, nil
}
