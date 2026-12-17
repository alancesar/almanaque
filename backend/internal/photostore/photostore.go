package photostore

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

	"almanaque/pkg/football"
)

const (
	maxPhotoBytes = 10 << 20
	clientTimeout = 30 * time.Second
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
	// Config is what tells one kind of picture from another: the extension of
	// its files and the User-Agent its downloads send.
	Config struct {
		// Extension is the file extension, without the dot. Stored files have
		// none that is meaningful: the API serves them sniffing the content type.
		Extension string
		UserAgent string
	}

	// Store is the photo store of a directory: it reports and downloads the
	// photos the usecases ask for.
	Store struct {
		config Config
		dir    string
		client *http.Client
	}
)

// NewStore returns a Store that keeps the photos under dir and downloads them
// with client.
func NewStore(config Config, dir string, client *http.Client) *Store {
	return &Store{config: config, dir: dir, client: client}
}

// Exists reports whether the photo of id is stored.
func (s Store) Exists(id uint) bool {
	return Exists(s.config, s.dir, id)
}

// Download fetches url and stores it as the photo of id.
func (s Store) Download(ctx context.Context, id uint, url string) error {
	return Download(ctx, s.config, s.client, s.dir, id, url)
}

// Path returns where the photo of id is stored.
func (s Store) Path(id uint) string {
	return Path(s.config, s.dir, id)
}

// Path returns where the photo of id is stored under dir.
func Path(config Config, dir string, id uint) string {
	return filepath.Join(dir, strconv.FormatUint(uint64(id), 10)+"."+config.Extension)
}

// Exists reports whether the photo of id is already stored.
func Exists(config Config, dir string, id uint) bool {
	info, err := os.Stat(Path(config, dir, id))

	return err == nil && info.Mode().IsRegular()
}

// Download fetches url and stores it as the photo of id, through a temporary
// file so a failed download never leaves a half-written photo.
func Download(ctx context.Context, config Config, client *http.Client, dir string, id uint, url string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}

	req.Header.Set("User-Agent", config.UserAgent)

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

	return os.Rename(tmp.Name(), Path(config, dir, id))
}

// NewClient returns the HTTP client Download is meant to be used with.
// When transport is nil, it falls back to http.DefaultTransport.
func NewClient(transport http.RoundTripper) *http.Client {
	if transport == nil {
		transport = http.DefaultTransport
	}

	return &http.Client{Timeout: clientTimeout, Transport: transport}
}
