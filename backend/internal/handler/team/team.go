// Package team serves the team endpoints: listing stored teams, a team's record,
// its squad in one edition, and head-to-head history against another team.
package team

import (
	"context"
	"fmt"
	"net/http"

	"almanaque/internal/handler"
	"almanaque/pkg/football"

	"github.com/go-chi/chi/v5"
)

type (
	// Lister is the usecase behind listing stored teams.
	Lister interface {
		Execute(ctx context.Context, filter football.TeamFilter) ([]football.Team, error)
	}

	// Getter is the usecase behind a team record.
	Getter interface {
		Execute(ctx context.Context, teamID uint) (football.Team, error)
	}

	// SquadGetter is the usecase behind a team's squad in a season.
	SquadGetter interface {
		Execute(ctx context.Context, teamID, seasonID uint) (football.Squad, error)
	}

	// CoachLister is the usecase behind a team's coaches in a season.
	CoachLister interface {
		Execute(ctx context.Context, teamID, seasonID uint) ([]football.Coach, error)
	}

	// HeadToHeadGetter is the usecase behind the historical matchup between
	// two teams.
	HeadToHeadGetter interface {
		Execute(ctx context.Context, filter football.HeadToHeadFilter) (football.HeadToHead, error)
	}

	// InternationalHeadToHeadGetter is the usecase behind the matchup between
	// two teams over every match FIFA has of them.
	InternationalHeadToHeadGetter interface {
		Execute(ctx context.Context, teamAID, teamBID uint, limit *uint) (football.InternationalHeadToHead, error)
	}

	// SummaryLister is the usecase behind every team's record in a competition.
	SummaryLister interface {
		Execute(ctx context.Context, competitionID uint) ([]football.TeamSummary, error)
	}

	// HistoryGetter is the usecase behind a team's record edition by edition.
	HistoryGetter interface {
		Execute(ctx context.Context, teamID, competitionID uint) (football.TeamHistory, error)
	}

	// Handler serves the team endpoints.
	Handler struct {
		responder  *handler.Responder
		visibility handler.SeasonVisibility
		teams      Lister
		team       Getter
		squad      SquadGetter
		headToHead HeadToHeadGetter
		summaries  SummaryLister
		history    HistoryGetter
		coaches    CoachLister
		// international is nil when the endpoint is not served.
		international InternationalHeadToHeadGetter
	}
)

// NewHandler returns a Handler backed by the given usecases. A squad answers
// 404 when the visibility hides its season.
func NewHandler(
	responder *handler.Responder,
	visibility handler.SeasonVisibility,
	teams Lister,
	team Getter,
	squad SquadGetter,
	headToHead HeadToHeadGetter,
	summaries SummaryLister,
	history HistoryGetter,
) *Handler {
	return &Handler{
		responder:  responder,
		visibility: visibility,
		teams:      teams,
		team:       team,
		squad:      squad,
		headToHead: headToHead,
		summaries:  summaries,
		history:    history,
	}
}

// WithCoaches returns a Handler that also serves a team's coaches in a season.
func (h Handler) WithCoaches(coaches CoachLister) *Handler {
	h.coaches = coaches

	return &h
}

// WithInternationalHeadToHead returns a Handler that also serves the matchup
// over every match FIFA has of the two teams.
func (h Handler) WithInternationalHeadToHead(international InternationalHeadToHeadGetter) *Handler {
	h.international = international

	return &h
}

// Routes returns the team routes, to be mounted at /teams.
func (h Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.List)
	r.Get("/summaries", h.Summaries)
	r.Get("/{teamID}", h.Get)
	r.Get("/{teamID}/history", h.History)
	r.With(h.responder.RequireVisibleSeason(h.visibility)).Get("/{teamID}/seasons/{seasonID}/squad", h.Squad)
	if h.coaches != nil {
		r.With(h.responder.RequireVisibleSeason(h.visibility)).Get("/{teamID}/seasons/{seasonID}/coaches", h.Coaches)
	}
	r.Get("/{teamID}/head-to-head/{opponentID}", h.HeadToHead)
	if h.international != nil {
		r.Get("/{teamID}/head-to-head/{opponentID}/international", h.InternationalHeadToHead)
	}

	return r
}

// List serves stored teams, optionally narrowed by gender, type and age_type
// query parameters.
func (h Handler) List(w http.ResponseWriter, r *http.Request) {
	filter, err := teamFilterFromRequest(r)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	teams, err := h.teams.Execute(r.Context(), filter)
	handler.RespondList(h.responder, w, r, teams, err)
}

// Summaries serves every team's record in the competition given by the
// required competition_id query parameter.
func (h Handler) Summaries(w http.ResponseWriter, r *http.Request) {
	competitionID, err := requiredQueryUint(r, "competition_id")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	summaries, err := h.summaries.Execute(r.Context(), competitionID)
	handler.RespondList(h.responder, w, r, summaries, err)
}

// History serves a team's record edition by edition in the competition given
// by the required competition_id query parameter.
func (h Handler) History(w http.ResponseWriter, r *http.Request) {
	teamID, err := handler.URLUint(r, "teamID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	competitionID, err := requiredQueryUint(r, "competition_id")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	history, err := h.history.Execute(r.Context(), teamID, competitionID)
	h.responder.Respond(w, r, history, err)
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

// Coaches serves a team's coaches in a season, the manager first. An edition
// without any answers an empty list.
func (h Handler) Coaches(w http.ResponseWriter, r *http.Request) {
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

	coaches, err := h.coaches.Execute(r.Context(), teamID, seasonID)
	handler.RespondList(h.responder, w, r, coaches, err)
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

// InternationalHeadToHead serves the matchup between two national teams over
// every match FIFA has of them, optionally with only the latest ones given by the
// limit query parameter. It answers 502 when FIFA does not.
func (h Handler) InternationalHeadToHead(w http.ResponseWriter, r *http.Request) {
	teamID, err := handler.URLUint(r, "teamID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	opponentID, err := handler.URLUint(r, "opponentID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	limit, err := handler.QueryUint(r, "limit")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h2h, err := h.international.Execute(r.Context(), teamID, opponentID, limit)
	h.responder.Respond(w, r, h2h, err)
}

func requiredQueryUint(r *http.Request, name string) (uint, error) {
	value, err := handler.QueryUint(r, name)
	if err != nil {
		return 0, err
	}

	if value == nil {
		return 0, fmt.Errorf("%w: %s is required", handler.ErrInvalidParam, name)
	}

	return *value, nil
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

func teamFilterFromRequest(r *http.Request) (football.TeamFilter, error) {
	var filter football.TeamFilter

	rawGender, err := handler.QueryUint(r, "gender")
	if err != nil {
		return football.TeamFilter{}, err
	}

	if rawGender != nil {
		gender := football.Gender(*rawGender)
		filter.Gender = &gender
	}

	rawType, err := handler.QueryUint(r, "type")
	if err != nil {
		return football.TeamFilter{}, err
	}

	if rawType != nil {
		teamType := football.TeamType(*rawType)
		filter.Type = &teamType
	}

	rawAgeType, err := handler.QueryUint(r, "age_type")
	if err != nil {
		return football.TeamFilter{}, err
	}

	if rawAgeType != nil {
		ageType := football.AgeType(*rawAgeType)
		filter.AgeType = &ageType
	}

	return filter, nil
}
