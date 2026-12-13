package stadiumphoto

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"fifa-dataset/pkg/football"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

const (
	// DefaultDir is where photos live when STADIUM_IMAGES_DIR is not set.
	DefaultDir = "data/stadiums"

	maxPhotoBytes = 10 << 20
	userAgent     = "fifa-dataset-stadium-images/1.0"
)

var (
	// ErrNotImage is returned when the source answers with something other
	// than an image.
	ErrNotImage = errors.New("response is not an image")

	// ErrRateLimited is returned when the source answers 429. It is
	// football.ErrRateLimited, which is what the usecases look for.
	ErrRateLimited = football.ErrRateLimited

	// ErrUnexpectedStatus is returned when the source answers with a status
	// other than 200.
	ErrUnexpectedStatus = errors.New("unexpected status")
)

type (
	// Store is the photo store of a directory: it reports and downloads the
	// photos the usecases ask for.
	Store struct {
		dir    string
		client *http.Client
	}
)

// NewStore returns a Store that keeps the photos under dir and downloads them
// with client.
func NewStore(dir string, client *http.Client) *Store {
	return &Store{dir: dir, client: client}
}

// Exists reports whether the stadium's photo is stored.
func (s Store) Exists(stadiumID uint) bool {
	return Exists(s.dir, stadiumID)
}

// Download fetches url and stores it as the stadium's photo.
func (s Store) Download(ctx context.Context, stadiumID uint, url string) error {
	return Download(ctx, s.client, s.dir, stadiumID, url)
}

// Path returns where the photo of the stadium is stored under dir. The file
// has no extension: the API serves it sniffing the content type.
func Path(dir string, stadiumID uint) string {
	return filepath.Join(dir, strconv.FormatUint(uint64(stadiumID), 10)+".img")
}

// Exists reports whether the stadium's photo is already stored.
func Exists(dir string, stadiumID uint) bool {
	info, err := os.Stat(Path(dir, stadiumID))

	return err == nil && info.Mode().IsRegular()
}

// Download fetches url and stores it as the stadium's photo, through a
// temporary file so a failed download never leaves a half-written photo.
func Download(ctx context.Context, client *http.Client, dir string, stadiumID uint, url string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}

	req.Header.Set("User-Agent", userAgent)

	resp, err := client.Do(req)
	if err != nil {
		return err
	}

	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode == http.StatusTooManyRequests {
		return ErrRateLimited
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%w: %s", ErrUnexpectedStatus, resp.Status)
	}

	if !strings.HasPrefix(resp.Header.Get("Content-Type"), "image/") {
		return fmt.Errorf("%w: %q", ErrNotImage, resp.Header.Get("Content-Type"))
	}

	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}

	tmp, err := os.CreateTemp(dir, "download-*")
	if err != nil {
		return err
	}

	defer func() {
		_ = os.Remove(tmp.Name())
	}()

	if _, err := io.Copy(tmp, io.LimitReader(resp.Body, maxPhotoBytes)); err != nil {
		_ = tmp.Close()
		return err
	}

	if err := tmp.Close(); err != nil {
		return err
	}

	return os.Rename(tmp.Name(), Path(dir, stadiumID))
}

// NewClient returns the HTTP client Download is meant to be used with.
func NewClient() *http.Client {
	return &http.Client{Timeout: 30 * time.Second, Transport: otelhttp.NewTransport(http.DefaultTransport)}
}
