package stadium

import (
	"context"
	"net/http"
	"os"

	"almanaque/internal/handler"
	"almanaque/internal/stadiumphoto"
	"almanaque/pkg/football"

	"github.com/go-chi/chi/v5"
)

const (
	photoCacheControl = "public, max-age=604800"
)

type (
	// Getter is the usecase behind a stadium with its seasons.
	Getter interface {
		Execute(ctx context.Context, stadiumID uint) (football.StadiumDetails, error)
	}

	// Handler serves the stadium endpoints.
	Handler struct {
		responder *handler.Responder
		stadium   Getter
		photoDir  string
	}
)

// NewHandler returns a Handler backed by the stadium usecase, serving photos
// stored under photoDir.
func NewHandler(responder *handler.Responder, stadium Getter, photoDir string) *Handler {
	return &Handler{
		responder: responder,
		stadium:   stadium,
		photoDir:  photoDir,
	}
}

// Routes returns the stadium routes, to be mounted at /stadiums.
func (h Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/{stadiumID}", h.Get)
	r.Get("/{stadiumID}/photo", h.Photo)

	return r
}

// Get serves a stadium with the seasons it hosted.
func (h Handler) Get(w http.ResponseWriter, r *http.Request) {
	stadiumID, err := handler.URLUint(r, "stadiumID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	details, err := h.stadium.Execute(r.Context(), stadiumID)
	h.responder.Respond(w, r, details, err)
}

// Photo serves the stored photo of a stadium, or 404 when there is none.
func (h Handler) Photo(w http.ResponseWriter, r *http.Request) {
	stadiumID, err := handler.URLUint(r, "stadiumID")
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	if !stadiumphoto.Exists(h.photoDir, stadiumID) {
		http.NotFound(w, r)
		return
	}

	//nolint:gosec // the path is photoDir plus a numeric stadium ID: nothing in it comes from the request as text
	file, err := os.Open(stadiumphoto.Path(h.photoDir, stadiumID))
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
	// The file is stored as <id>.img. http.ServeFile would guess the type from that
	// extension, which the host's mime database may map to something else (Ubuntu
	// answers application/vnd.efi.img); ServeContent with no name sniffs the bytes.
	http.ServeContent(w, r, "", info.ModTime(), file)
}
