// Package player serves the player endpoints: every individual award, a
// player's profile, the search by name and the stored photo.
package player

import (
	"context"
	"net/http"
	"os"

	"almanaque/internal/handler"
	"almanaque/internal/playerphoto"
	"almanaque/pkg/football"

	"github.com/go-chi/chi/v5"
)

const (
	photoCacheControl = "public, max-age=604800"
)

type (
	// AwardLister is the usecase behind the list of every award.
	AwardLister interface {
		Execute(ctx context.Context) ([]football.AwardEntry, error)
	}

	// ProfileGetter is the usecase behind a player's profile.
	ProfileGetter interface {
		Execute(ctx context.Context, playerID uint) (football.PlayerProfile, error)
	}

	// StatisticsLister is the usecase behind a player's statistics per edition.
	StatisticsLister interface {
		Execute(ctx context.Context, playerID uint) ([]football.PlayerSeasonStatistics, error)
	}

	// Searcher is the usecase behind the player search.
	Searcher interface {
		Execute(ctx context.Context, query string) ([]football.Player, error)
	}

	// Handler serves the player endpoints.
	Handler struct {
		responder *handler.Responder
		awards    AwardLister
		profile   ProfileGetter
		search    Searcher
		stats     StatisticsLister
		photoDir  string
	}
)

// NewHandler returns a Handler backed by the given usecases.
func NewHandler(
	responder *handler.Responder, awards AwardLister, profile ProfileGetter, search Searcher, stats StatisticsLister,
) *Handler {
	return &Handler{
		responder: responder,
		awards:    awards,
		profile:   profile,
		search:    search,
		stats:     stats,
	}
}

// WithPhotos returns a Handler that also serves the player photos stored under
// dir (PLAYER_IMAGES_DIR, the directory the worker downloads them to).
func (h Handler) WithPhotos(dir string) *Handler {
	h.photoDir = dir

	return &h
}

// Routes returns the player routes, to be mounted at /players.
func (h Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/awards", h.Awards)
	r.Get("/search", h.Search)
	r.Get("/{playerID}", h.Get)
	r.Get("/{playerID}/statistics", h.Statistics)

	if h.photoDir != "" {
		r.Get("/{playerID}/photo", h.Photo)
	}

	return r
}

// Awards serves every individual award, newest edition first.
func (h Handler) Awards(w http.ResponseWriter, r *http.Request) {
	awards, err := h.awards.Execute(r.Context())
	handler.RespondList(h.responder, w, r, awards, err)
}

// Search serves the players whose name contains the q query parameter.
func (h Handler) Search(w http.ResponseWriter, r *http.Request) {
	players, err := h.search.Execute(r.Context(), r.URL.Query().Get("q"))
	handler.RespondList(h.responder, w, r, players, err)
}

// Get serves a player with every award won.
func (h Handler) Get(w http.ResponseWriter, r *http.Request) {
	playerID, err := handler.URLUint(r, "playerID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	profile, err := h.profile.Execute(r.Context(), playerID)
	h.responder.Respond(w, r, profile, err)
}

// Statistics serves a player's fdh-api statistics, one entry per edition they
// have data for, newest first. A player without any gets an empty list.
func (h Handler) Statistics(w http.ResponseWriter, r *http.Request) {
	playerID, err := handler.URLUint(r, "playerID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	stats, err := h.stats.Execute(r.Context(), playerID)
	handler.RespondList(h.responder, w, r, stats, err)
}

// Photo serves the stored photo of a player, or 404 when there is none: FIFA has
// pictures for the 2022 and 2026 World Cups only, so the 404 is the normal
// answer for most players and the frontend shows a placeholder for it.
func (h Handler) Photo(w http.ResponseWriter, r *http.Request) {
	playerID, err := handler.URLUint(r, "playerID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	if !playerphoto.Exists(h.photoDir, playerID) {
		http.NotFound(w, r)
		return
	}

	//nolint:gosec // the path is photoDir plus a numeric player ID: nothing in it comes from the request as text
	file, err := os.Open(playerphoto.Path(h.photoDir, playerID))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer func() { _ = file.Close() }()

	info, err := file.Stat()
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	w.Header().Set("Cache-Control", photoCacheControl)
	// The file is stored as <id>.img: ServeContent with no name sniffs the bytes
	// instead of trusting the host's mime database for that extension.
	http.ServeContent(w, r, "", info.ModTime(), file)
}
