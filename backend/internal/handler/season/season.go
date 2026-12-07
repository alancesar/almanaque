// Package season serves the endpoints scoped to one edition: its overview,
// top scorers, group standings, knockout bracket, matches, teams and
// stadiums.
package season

import (
	"context"
	"net/http"

	"fifa-dataset/internal/handler"
	"fifa-dataset/pkg/football"

	"github.com/go-chi/chi/v5"
)

type (
	// OverviewGetter is the usecase behind a season's landing page.
	OverviewGetter interface {
		Execute(ctx context.Context, seasonID uint) (football.SeasonOverview, error)
	}

	// TopScorerLister is the usecase behind a season's top scorers.
	TopScorerLister interface {
		Execute(ctx context.Context, seasonID uint) ([]football.TopScorerEntry, error)
	}

	// StandingsGetter is the usecase behind a season's group tables.
	StandingsGetter interface {
		Execute(ctx context.Context, seasonID uint) ([]football.GroupStanding, error)
	}

	// BracketGetter is the usecase behind a season's knockout bracket.
	BracketGetter interface {
		Execute(ctx context.Context, seasonID uint) ([]football.KnockoutStage, error)
	}

	// MatchLister is the usecase behind a season's match list.
	MatchLister interface {
		Execute(ctx context.Context, filter football.MatchFilter) ([]football.MatchEntry, error)
	}

	// TeamLister is the usecase behind a season's teams.
	TeamLister interface {
		Execute(ctx context.Context, seasonID uint) ([]football.SeasonTeam, error)
	}

	// StadiumLister is the usecase behind a season's stadiums.
	StadiumLister interface {
		Execute(ctx context.Context, seasonID uint) ([]football.StadiumSummary, error)
	}

	// Handler serves the season endpoints.
	Handler struct {
		responder  *handler.Responder
		overview   OverviewGetter
		topScorers TopScorerLister
		standings  StandingsGetter
		bracket    BracketGetter
		matches    MatchLister
		teams      TeamLister
		stadiums   StadiumLister
	}
)

// NewHandler returns a Handler backed by the given usecases.
func NewHandler(
	responder *handler.Responder,
	overview OverviewGetter,
	topScorers TopScorerLister,
	standings StandingsGetter,
	bracket BracketGetter,
	matches MatchLister,
	teams TeamLister,
	stadiums StadiumLister,
) *Handler {
	return &Handler{
		responder:  responder,
		overview:   overview,
		topScorers: topScorers,
		standings:  standings,
		bracket:    bracket,
		matches:    matches,
		teams:      teams,
		stadiums:   stadiums,
	}
}

// Routes returns the season routes, to be mounted at /seasons.
func (h Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/{seasonID}/overview", h.Overview)
	r.Get("/{seasonID}/top-scorers", h.TopScorers)
	r.Get("/{seasonID}/standings", h.Standings)
	r.Get("/{seasonID}/bracket", h.Bracket)
	r.Get("/{seasonID}/matches", h.Matches)
	r.Get("/{seasonID}/teams", h.Teams)
	r.Get("/{seasonID}/stadiums", h.Stadiums)

	return r
}

// Overview serves a season's totals and stages.
func (h Handler) Overview(w http.ResponseWriter, r *http.Request) {
	seasonID, err := handler.URLUint(r, "seasonID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	overview, err := h.overview.Execute(r.Context(), seasonID)
	h.responder.Respond(w, r, overview, err)
}

// TopScorers serves a season's top scorers.
func (h Handler) TopScorers(w http.ResponseWriter, r *http.Request) {
	seasonID, err := handler.URLUint(r, "seasonID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	scorers, err := h.topScorers.Execute(r.Context(), seasonID)
	handler.RespondList(h.responder, w, r, scorers, err)
}

// Standings serves a season's group tables.
func (h Handler) Standings(w http.ResponseWriter, r *http.Request) {
	seasonID, err := handler.URLUint(r, "seasonID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	standings, err := h.standings.Execute(r.Context(), seasonID)
	handler.RespondList(h.responder, w, r, standings, err)
}

// Bracket serves a season's knockout rounds with their matches.
func (h Handler) Bracket(w http.ResponseWriter, r *http.Request) {
	seasonID, err := handler.URLUint(r, "seasonID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	bracket, err := h.bracket.Execute(r.Context(), seasonID)
	handler.RespondList(h.responder, w, r, bracket, err)
}

// Matches serves a season's matches, narrowed by the optional stage_id,
// group_id and team_id query parameters.
func (h Handler) Matches(w http.ResponseWriter, r *http.Request) {
	filter, err := filterFromRequest(r)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	matches, err := h.matches.Execute(r.Context(), filter)
	handler.RespondList(h.responder, w, r, matches, err)
}

// Teams serves the teams that played a season.
func (h Handler) Teams(w http.ResponseWriter, r *http.Request) {
	seasonID, err := handler.URLUint(r, "seasonID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	teams, err := h.teams.Execute(r.Context(), seasonID)
	handler.RespondList(h.responder, w, r, teams, err)
}

// Stadiums serves the stadiums a season played at.
func (h Handler) Stadiums(w http.ResponseWriter, r *http.Request) {
	seasonID, err := handler.URLUint(r, "seasonID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	stadiums, err := h.stadiums.Execute(r.Context(), seasonID)
	handler.RespondList(h.responder, w, r, stadiums, err)
}

func filterFromRequest(r *http.Request) (football.MatchFilter, error) {
	seasonID, err := handler.URLUint(r, "seasonID")
	if err != nil {
		return football.MatchFilter{}, err
	}

	filter := football.MatchFilter{SeasonID: seasonID}

	if filter.StageID, err = handler.QueryUint(r, "stage_id"); err != nil {
		return football.MatchFilter{}, err
	}

	if filter.GroupID, err = handler.QueryUint(r, "group_id"); err != nil {
		return football.MatchFilter{}, err
	}

	if filter.TeamID, err = handler.QueryUint(r, "team_id"); err != nil {
		return football.MatchFilter{}, err
	}

	return filter, nil
}
