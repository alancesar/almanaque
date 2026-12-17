package playerphoto

import (
	"context"
	"net/http"

	"almanaque/internal/photostore"
)

const (
	// DefaultDir is where photos live when PLAYER_IMAGES_DIR is not set.
	DefaultDir = "data/players"

	userAgent = "almanaque-player-images/1.0"
)

var (
	// ErrNotImage is returned when the source answers with something other
	// than an image.
	ErrNotImage = photostore.ErrNotImage

	// ErrRateLimited is returned when the source answers 429. It is
	// football.ErrRateLimited, which is what the usecases look for.
	ErrRateLimited = photostore.ErrRateLimited

	// ErrUnexpectedStatus is returned when the source answers with a status
	// other than 200.
	ErrUnexpectedStatus = photostore.ErrUnexpectedStatus

	// config names the files `<id>.img`, like the stadium photos, in a
	// directory of their own.
	config = photostore.Config{Extension: "img", UserAgent: userAgent}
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

// Path returns where the photo of the player is stored under dir.
func Path(dir string, playerID uint) string {
	return photostore.Path(config, dir, playerID)
}

// Exists reports whether the player's photo is already stored.
func Exists(dir string, playerID uint) bool {
	return photostore.Exists(config, dir, playerID)
}

// Download fetches url and stores it as the player's photo, through a temporary
// file so a failed download never leaves a half-written photo.
func Download(ctx context.Context, client *http.Client, dir string, playerID uint, url string) error {
	return photostore.Download(ctx, config, client, dir, playerID, url)
}

// NewClient returns the HTTP client Download is meant to be used with.
// When transport is nil, it falls back to http.DefaultTransport.
func NewClient(transport http.RoundTripper) *http.Client {
	return photostore.NewClient(transport)
}
