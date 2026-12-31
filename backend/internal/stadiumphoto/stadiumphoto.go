package stadiumphoto

import (
	"context"
	"net/http"

	"almanaque/internal/photostore"
)

const (
	// DefaultDir is where photos live when STADIUM_IMAGES_DIR is not set.
	DefaultDir = "data/stadiums"

	userAgent = "almanaque-stadium-images/1.0"
)

var (
	// ErrNotImage is returned when the source answers with something other
	// than an image.
	ErrNotImage = photostore.ErrNotImage

	// ErrRateLimited is returned when the source answers 429. It is
	// apperr.ErrRateLimited, which is what the usecases look for.
	ErrRateLimited = photostore.ErrRateLimited

	// ErrUnexpectedStatus is returned when the source answers with a status
	// other than 200.
	ErrUnexpectedStatus = photostore.ErrUnexpectedStatus

	// config keeps the files the stadium photos always had: `<id>.img`. The photos
	// come from Wikimedia, in full size and reduced; Commons redirects to both.
	config = photostore.Config{
		Extension: "img", UserAgent: userAgent,
		RedirectHosts: []string{"commons.wikimedia.org", "upload.wikimedia.org", "thumb.wikimedia.org"},
	}
)

type (
	// Store is the photo store of a directory: it reports and downloads the
	// photos the usecases ask for.
	Store = photostore.Store
)

// NewStore returns a Store that keeps the photos under dir and downloads them
// with client.
func NewStore(dir string, client *http.Client) *Store {
	return photostore.NewStore(config, dir, client)
}

// Path returns where the photo of the stadium is stored under dir. The file
// has no extension that matters: the API serves it sniffing the content type.
func Path(dir string, stadiumID uint) string {
	return photostore.Path(config, dir, stadiumID)
}

// Exists reports whether the stadium's photo is already stored.
func Exists(dir string, stadiumID uint) bool {
	return photostore.Exists(config, dir, stadiumID)
}

// Download fetches url and stores it as the stadium's photo, through a
// temporary file so a failed download never leaves a half-written photo.
func Download(ctx context.Context, client *http.Client, dir string, stadiumID uint, url string) error {
	return photostore.Download(ctx, config, client, dir, stadiumID, url)
}

// NewClient returns the HTTP client Download is meant to be used with.
// When transport is nil, it falls back to http.DefaultTransport.
func NewClient(transport http.RoundTripper) *http.Client {
	return photostore.NewClient(transport)
}
