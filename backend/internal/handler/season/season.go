// Package season serves the endpoints scoped to one edition: its overview,
// top scorers, awards, group standings, knockout bracket, matches, teams and
// stadiums.
package season

import (
	"context"
	"fmt"
	"net/http"

	"almanaque/internal/handler"
	"almanaque/pkg/football"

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

	// TopAssistLister is the usecase behind a season's top assisters.
	TopAssistLister interface {
		Execute(ctx context.Context, seasonID uint) ([]football.TopAssistEntry, error)
	}

	// TopAttemptLister is the usecase behind a season's top attempts.
	TopAttemptLister interface {
		Execute(ctx context.Context, seasonID uint) ([]football.TopAttemptEntry, error)
	}

	// TopCardLister is the usecase behind a season's top cards.
	TopCardLister interface {
		Execute(ctx context.Context, seasonID uint) ([]football.TopCardEntry, error)
	}

	// TopSaverLister is the usecase behind a season's top goalkeeper saves.
	TopSaverLister interface {
		Execute(ctx context.Context, seasonID uint) ([]football.TopSaverEntry, error)
	}

	// AwardLister is the usecase behind a season's individual awards.
	AwardLister interface {
		Execute(ctx context.Context, seasonID uint) ([]football.AwardEntry, error)
	}

	// StandingsGetter is the usecase behind a season's group tables.
	StandingsGetter interface {
		Execute(ctx context.Context, seasonID uint) ([]football.GroupStanding, error)
	}

	// ThirdPlaceLister is the usecase behind a season's ranking of third-placed
	// teams.
	ThirdPlaceLister interface {
		Execute(ctx context.Context, seasonID uint) ([]football.ThirdPlaceEntry, error)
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

	// PlayerRankingLister is the usecase behind a season's player rankings built
	// from the fdh-api statistics (expected goals, pressures, saves, speed...).
	PlayerRankingLister interface {
		Execute(ctx context.Context, seasonID uint, metric string) (football.PlayerStatRanking, error)
	}

	// TeamRankingLister is the usecase behind a season's team rankings built
	// from the fdh-api statistics (expected goals, distance, possession...).
	TeamRankingLister interface {
		Execute(ctx context.Context, seasonID uint, metric string) (football.TeamStatRanking, error)
	}

	// TeamProfileLister is the usecase behind the tactical profile of every
	// team of a season, built from the fdh-api statistics.
	TeamProfileLister interface {
		Execute(ctx context.Context, seasonID uint) ([]football.TeamProfile, error)
	}

	// PowerRankingLister is the usecase behind the top of a season's power
	// ranking category.
	PowerRankingLister interface {
		Execute(ctx context.Context, seasonID uint, category string) (football.SeasonPowerRanking, error)
	}

	// ProbabilityLister is the usecase behind the odds of a season's upcoming
	// matches.
	ProbabilityLister interface {
		Execute(ctx context.Context, seasonID uint) ([]football.MatchProbability, error)
	}

	// Usecases groups the read usecases served by Handler.
	Usecases struct {
		Overview       OverviewGetter
		TopScorers     TopScorerLister
		TopAssists     TopAssistLister
		TopAttempts    TopAttemptLister
		TopCards       TopCardLister
		TopSavers      TopSaverLister
		Awards         AwardLister
		Standings      StandingsGetter
		ThirdPlace     ThirdPlaceLister
		Bracket        BracketGetter
		Matches        MatchLister
		Teams          TeamLister
		Stadiums       StadiumLister
		PlayerRankings PlayerRankingLister
		TeamRankings   TeamRankingLister
		TeamProfiles   TeamProfileLister
		PowerRanking   PowerRankingLister
		Probabilities  ProbabilityLister
	}

	// Handler serves the season endpoints.
	Handler struct {
		responder  *handler.Responder
		visibility handler.SeasonVisibility
		usecases   Usecases
	}
)

// NewHandler returns a Handler backed by the given usecases. Every route
// answers 404 for a season the visibility hides.
func NewHandler(responder *handler.Responder, visibility handler.SeasonVisibility, usecases Usecases) *Handler {
	return &Handler{
		responder:  responder,
		visibility: visibility,
		usecases:   usecases,
	}
}

// Routes returns the season routes, to be mounted at /seasons.
func (h Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Route("/{seasonID}", func(r chi.Router) {
		r.Use(h.responder.RequireVisibleSeason(h.visibility))
		r.Get("/overview", h.Overview)
		r.Get("/top-scorers", h.TopScorers)
		r.Get("/top-assists", h.TopAssists)
		r.Get("/top-attempts", h.TopAttempts)
		r.Get("/top-cards", h.TopCards)
		r.Get("/top-savers", h.TopSavers)
		r.Get("/awards", h.Awards)
		r.Get("/standings", h.Standings)
		r.Get("/third-place", h.ThirdPlace)
		r.Get("/bracket", h.Bracket)
		r.Get("/matches", h.Matches)
		r.Get("/teams", h.Teams)
		r.Get("/stadiums", h.Stadiums)
		r.Get("/player-rankings/{metric}", h.PlayerRankings)
		r.Get("/team-rankings/{metric}", h.TeamRankings)
		r.Get("/team-profiles", h.TeamProfiles)
		r.Get("/power-ranking", h.PowerRanking)
		r.Get("/probabilities", h.Probabilities)
	})

	return r
}

// Overview serves a season's totals and stages.
func (h Handler) Overview(w http.ResponseWriter, r *http.Request) {
	seasonID, err := handler.URLUint(r, "seasonID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	overview, err := h.usecases.Overview.Execute(r.Context(), seasonID)
	h.responder.Respond(w, r, overview, err)
}

// TopScorers serves a season's top scorers.
func (h Handler) TopScorers(w http.ResponseWriter, r *http.Request) {
	seasonID, err := handler.URLUint(r, "seasonID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	scorers, err := h.usecases.TopScorers.Execute(r.Context(), seasonID)
	handler.RespondList(h.responder, w, r, scorers, err)
}

// TopAssists serves a season's top assisters.
func (h Handler) TopAssists(w http.ResponseWriter, r *http.Request) {
	seasonID, err := handler.URLUint(r, "seasonID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	assists, err := h.usecases.TopAssists.Execute(r.Context(), seasonID)
	handler.RespondList(h.responder, w, r, assists, err)
}

// TopAttempts serves a season's top attempts.
func (h Handler) TopAttempts(w http.ResponseWriter, r *http.Request) {
	seasonID, err := handler.URLUint(r, "seasonID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	attempts, err := h.usecases.TopAttempts.Execute(r.Context(), seasonID)
	handler.RespondList(h.responder, w, r, attempts, err)
}

// TopCards serves a season's disciplinary cards ranking.
func (h Handler) TopCards(w http.ResponseWriter, r *http.Request) {
	seasonID, err := handler.URLUint(r, "seasonID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	cards, err := h.usecases.TopCards.Execute(r.Context(), seasonID)
	handler.RespondList(h.responder, w, r, cards, err)
}

// Awards serves a season's individual awards.
func (h Handler) Awards(w http.ResponseWriter, r *http.Request) {
	seasonID, err := handler.URLUint(r, "seasonID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	awards, err := h.usecases.Awards.Execute(r.Context(), seasonID)
	handler.RespondList(h.responder, w, r, awards, err)
}

// TopSavers serves a season's goalkeeper saves ranking.
func (h Handler) TopSavers(w http.ResponseWriter, r *http.Request) {
	seasonID, err := handler.URLUint(r, "seasonID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	savers, err := h.usecases.TopSavers.Execute(r.Context(), seasonID)
	handler.RespondList(h.responder, w, r, savers, err)
}

// Standings serves a season's group tables.
func (h Handler) Standings(w http.ResponseWriter, r *http.Request) {
	seasonID, err := handler.URLUint(r, "seasonID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	standings, err := h.usecases.Standings.Execute(r.Context(), seasonID)
	handler.RespondList(h.responder, w, r, standings, err)
}

// ThirdPlace serves the ranking of a season's third-placed teams, best first. An
// edition without the ranking answers an empty list.
func (h Handler) ThirdPlace(w http.ResponseWriter, r *http.Request) {
	seasonID, err := handler.URLUint(r, "seasonID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	entries, err := h.usecases.ThirdPlace.Execute(r.Context(), seasonID)
	handler.RespondList(h.responder, w, r, entries, err)
}

// Bracket serves a season's knockout rounds with their matches.
func (h Handler) Bracket(w http.ResponseWriter, r *http.Request) {
	seasonID, err := handler.URLUint(r, "seasonID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	bracket, err := h.usecases.Bracket.Execute(r.Context(), seasonID)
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

	matches, err := h.usecases.Matches.Execute(r.Context(), filter)
	handler.RespondList(h.responder, w, r, matches, err)
}

// Teams serves the teams that played a season.
func (h Handler) Teams(w http.ResponseWriter, r *http.Request) {
	seasonID, err := handler.URLUint(r, "seasonID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	teams, err := h.usecases.Teams.Execute(r.Context(), seasonID)
	handler.RespondList(h.responder, w, r, teams, err)
}

// Stadiums serves the stadiums a season played at.
func (h Handler) Stadiums(w http.ResponseWriter, r *http.Request) {
	seasonID, err := handler.URLUint(r, "seasonID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	stadiums, err := h.usecases.Stadiums.Execute(r.Context(), seasonID)
	handler.RespondList(h.responder, w, r, stadiums, err)
}

// Probabilities serves the odds of each outcome of a season's upcoming matches,
// from FIFA's ranking of both sides. Matches with a side not decided, or a side
// without a ranking, are not listed.
func (h Handler) Probabilities(w http.ResponseWriter, r *http.Request) {
	seasonID, err := handler.URLUint(r, "seasonID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	probabilities, err := h.usecases.Probabilities.Execute(r.Context(), seasonID)
	handler.RespondList(h.responder, w, r, probabilities, err)
}

// PlayerRankings serves a season's ranking on one fdh-api metric, such as xg,
// pressures, saves, clean-sheets, top-speed or distance. An unknown metric
// answers 400; a season FIFA has no statistics for answers an empty ranking.
func (h Handler) PlayerRankings(w http.ResponseWriter, r *http.Request) {
	seasonID, err := handler.URLUint(r, "seasonID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	ranking, err := h.usecases.PlayerRankings.Execute(r.Context(), seasonID, chi.URLParam(r, "metric"))
	h.responder.Respond(w, r, ranking, err)
}

// TeamRankings serves a season's team ranking on one fdh-api metric.
func (h Handler) TeamRankings(w http.ResponseWriter, r *http.Request) {
	seasonID, err := handler.URLUint(r, "seasonID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	ranking, err := h.usecases.TeamRankings.Execute(r.Context(), seasonID, chi.URLParam(r, "metric"))
	h.responder.Respond(w, r, ranking, err)
}

// TeamProfiles serves the tactical profile of every team of a season: each
// fdh-api metric with the team's value and its rank among the teams that have it.
func (h Handler) TeamProfiles(w http.ResponseWriter, r *http.Request) {
	seasonID, err := handler.URLUint(r, "seasonID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	profiles, err := h.usecases.TeamProfiles.Execute(r.Context(), seasonID)
	if profiles == nil {
		profiles = []football.TeamProfile{}
	}

	h.responder.Respond(w, r, profiles, err)
}

// PowerRanking serves the top of a season's power ranking category (the
// `category` query parameter, attacking by default).
func (h Handler) PowerRanking(w http.ResponseWriter, r *http.Request) {
	seasonID, err := handler.URLUint(r, "seasonID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	ranking, err := h.usecases.PowerRanking.Execute(r.Context(), seasonID, r.URL.Query().Get("category"))
	h.responder.Respond(w, r, ranking, err)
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

	if raw := r.URL.Query().Get("status"); raw != "" {
		status := football.ParseMatchStatus(raw)
		if status == football.MatchStatusUnknown {
			return football.MatchFilter{}, fmt.Errorf("%w: status %q is not a match status", handler.ErrInvalidParam, raw)
		}

		filter.Status = &status
	}

	return filter, nil
}
