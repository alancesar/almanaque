package usecase

import (
	"context"
	"fmt"
	"net/url"

	"almanaque/pkg/football"
)

const (
	// playerPhotoHost is the only host a player photo is downloaded from: the
	// URL comes in an event, and an event is not trusted to point anywhere else.
	playerPhotoHost = "digitalhub.fifa.com"

	// defaultPlayerPhotoConcurrency caps the downloads in flight toward the
	// photo source. The router already hands the consumer one message at a time,
	// so this only matters if that ever changes.
	defaultPlayerPhotoConcurrency = 4

	// PlayerPhotoDownloaded is the result of an event whose photo was downloaded.
	PlayerPhotoDownloaded = "downloaded"

	// PlayerPhotoSkipped is the result of an event whose photo was already stored
	// with the same GUID.
	PlayerPhotoSkipped = "skipped"

	// PlayerPhotoFailed is the result of an attempt that returned an error.
	PlayerPhotoFailed = "failed"
)

type (
	// PlayerPhotoFiles is where the photos live: it says whether one is stored
	// and downloads one from its source.
	PlayerPhotoFiles interface {
		Exists(playerID uint) bool
		// Download stores the photo at url as the player's. A rate-limited source
		// returns an error wrapping football.ErrRateLimited.
		Download(ctx context.Context, playerID uint, url string) error
	}

	// PlayerPhotoMarker remembers which picture GUID was downloaded for a player.
	PlayerPhotoMarker interface {
		DownloadedGUID(ctx context.Context, playerID uint) (string, bool)
		MarkDownloaded(ctx context.Context, playerID uint, guid string)
	}

	// PlayerPhotoObserver is told the result of each event: PlayerPhotoDownloaded,
	// PlayerPhotoSkipped or PlayerPhotoFailed.
	PlayerPhotoObserver interface {
		Observe(result string)
	}

	// FetchPlayerPhoto downloads the photo of the player an event announces. It is
	// the idempotent side of PLAYER_PHOTO_SAVED, which the ingestion publishes for
	// every picture on every run.
	FetchPlayerPhoto struct {
		files    PlayerPhotoFiles
		marker   PlayerPhotoMarker
		observer PlayerPhotoObserver
		slots    chan struct{}
	}
)

// NewFetchPlayerPhoto wires a FetchPlayerPhoto from its photo files and marker.
func NewFetchPlayerPhoto(files PlayerPhotoFiles, marker PlayerPhotoMarker) *FetchPlayerPhoto {
	return &FetchPlayerPhoto{
		files:  files,
		marker: marker,
		slots:  make(chan struct{}, defaultPlayerPhotoConcurrency),
	}
}

// WithObserver returns the use case also reporting each result to observer.
func (uc FetchPlayerPhoto) WithObserver(observer PlayerPhotoObserver) *FetchPlayerPhoto {
	uc.observer = observer

	return &uc
}

// WithConcurrency returns the use case downloading at most n photos at a time.
func (uc FetchPlayerPhoto) WithConcurrency(n int) *FetchPlayerPhoto {
	uc.slots = make(chan struct{}, max(n, 1))

	return &uc
}

// Execute downloads the photo unless it is stored and its GUID is the one
// already downloaded; a replaced GUID downloads it again. The GUID is recorded
// only after the download succeeded, so a failure is retried from scratch. A URL
// that is not https on the FIFA photo host fails with football.ErrInvalidInput
// and nothing is requested; a rate-limited source returns an error wrapping
// football.ErrRateLimited, which the router's retry backs off on.
func (uc FetchPlayerPhoto) Execute(ctx context.Context, photo football.PlayerPhoto) (err error) {
	defer func() {
		if err != nil {
			uc.observe(PlayerPhotoFailed)
		}
	}()

	if err := validatePlayerPhoto(photo); err != nil {
		return err
	}

	if uc.files.Exists(photo.PlayerID) {
		if guid, ok := uc.marker.DownloadedGUID(ctx, photo.PlayerID); ok && guid == photo.PictureGUID {
			uc.observe(PlayerPhotoSkipped)

			return nil
		}
	}

	select {
	case uc.slots <- struct{}{}:
		defer func() {
			<-uc.slots
		}()
	case <-ctx.Done():
		return ctx.Err()
	}

	if err := uc.files.Download(ctx, photo.PlayerID, photo.PictureURL); err != nil {
		return fmt.Errorf("download photo of player %d: %w", photo.PlayerID, err)
	}

	uc.marker.MarkDownloaded(ctx, photo.PlayerID, photo.PictureGUID)
	uc.observe(PlayerPhotoDownloaded)

	return nil
}

func (uc FetchPlayerPhoto) observe(result string) {
	if uc.observer != nil {
		uc.observer.Observe(result)
	}
}

func validatePlayerPhoto(photo football.PlayerPhoto) error {
	if photo.PlayerID == 0 || photo.PictureGUID == "" {
		return fmt.Errorf("%w: player photo without a player or a GUID", football.ErrInvalidInput)
	}

	u, err := url.Parse(photo.PictureURL)
	if err != nil || u.Scheme != "https" || u.Hostname() != playerPhotoHost || u.User != nil {
		return fmt.Errorf("%w: photo URL of player %d is not an https URL on %s", football.ErrInvalidInput, photo.PlayerID, playerPhotoHost)
	}

	return nil
}
