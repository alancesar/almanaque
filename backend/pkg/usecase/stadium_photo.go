package usecase

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"fifa-dataset/pkg/event"
	"fifa-dataset/pkg/football"
)

const (
	// stadiumPhotoPause keeps a run under the photo source's rate limit;
	// stadiumPhotoRetryWait is how long to wait before the one retry after a
	// rate-limited answer.
	stadiumPhotoPause     = time.Second
	stadiumPhotoRetryWait = 10 * time.Second
)

type (
	// StadiumPhotoStore is where the photos live: it says whether one is
	// stored and downloads one from its source.
	StadiumPhotoStore interface {
		Exists(stadiumID uint) bool
		// Download stores the photo at url as the stadium's. A rate-limited
		// source returns an error wrapping football.ErrRateLimited.
		Download(ctx context.Context, stadiumID uint, url string) error
	}

	// StadiumPhotoLister is what ListSeasonStadiumPhotos reads.
	StadiumPhotoLister interface {
		GetSeasonByID(ctx context.Context, seasonID uint) (football.Season, error)
		ListSeasonStadiumPhotos(ctx context.Context, seasonID uint) ([]football.StadiumPhoto, error)
		GetLastStadiumPhotosRun(ctx context.Context, seasonID uint) (football.JobRun, error)
	}

	// StadiumPhotoRunRecorder is what RequestStadiumPhotosDownload needs to
	// validate its target and record the queued run.
	StadiumPhotoRunRecorder interface {
		GetSeasonByID(ctx context.Context, seasonID uint) (football.Season, error)
		ListSeasonStadiumPhotos(ctx context.Context, seasonID uint) ([]football.StadiumPhoto, error)
		CreateStadiumPhotosRun(ctx context.Context, seasonID uint) (football.JobRun, error)
		FinishStadiumPhotosRun(ctx context.Context, runID uint, result football.StadiumPhotosResult, failure string) error
	}

	// StadiumPhotosDownloadPublisher publishes commands requesting the download
	// of a season's stadium photos.
	StadiumPhotosDownloadPublisher interface {
		PublishStadiumPhotosDownloadRequested(ctx context.Context, runID, seasonID, stadiumID uint) error
	}

	// StadiumPhotoRunStore is what RunStadiumPhotosDownload needs to report on a
	// run besides the photo store itself.
	StadiumPhotoRunStore interface {
		StartJobRun(ctx context.Context, runID uint) (football.JobStatus, error)
		ListSeasonStadiumPhotos(ctx context.Context, seasonID uint) ([]football.StadiumPhoto, error)
		RecordStadiumPhotoAttempt(ctx context.Context, stadiumID uint, failure string) error
		FinishStadiumPhotosRun(ctx context.Context, runID uint, result football.StadiumPhotosResult, failure string) error
	}

	// ListSeasonStadiumPhotos lists the stadiums of a season's matches with the
	// state of their photos and the last download run.
	ListSeasonStadiumPhotos struct {
		r     StadiumPhotoLister
		store StadiumPhotoStore
	}

	// RequestStadiumPhotosDownload queues the download of a season's stadium
	// photos, or of one stadium's, for the worker.
	RequestStadiumPhotosDownload struct {
		r StadiumPhotoRunRecorder
		p StadiumPhotosDownloadPublisher
	}

	// RunStadiumPhotosDownload is the worker side: it downloads the photos of a
	// queued run and records the outcome on the run and on each stadium.
	RunStadiumPhotosDownload struct {
		r         StadiumPhotoRunStore
		store     StadiumPhotoStore
		pause     time.Duration
		retryWait time.Duration
	}
)

// NewListSeasonStadiumPhotos wires a ListSeasonStadiumPhotos from its
// repository and photo store.
func NewListSeasonStadiumPhotos(r StadiumPhotoLister, store StadiumPhotoStore) *ListSeasonStadiumPhotos {
	return &ListSeasonStadiumPhotos{r: r, store: store}
}

// NewRequestStadiumPhotosDownload wires a RequestStadiumPhotosDownload from its
// repository and command publisher.
func NewRequestStadiumPhotosDownload(r StadiumPhotoRunRecorder, p StadiumPhotosDownloadPublisher) *RequestStadiumPhotosDownload {
	return &RequestStadiumPhotosDownload{r: r, p: p}
}

// NewRunStadiumPhotosDownload wires a RunStadiumPhotosDownload from its
// repository and photo store, pausing between downloads to respect the source's
// rate limit.
func NewRunStadiumPhotosDownload(r StadiumPhotoRunStore, store StadiumPhotoStore) *RunStadiumPhotosDownload {
	return &RunStadiumPhotosDownload{r: r, store: store, pause: stadiumPhotoPause, retryWait: stadiumPhotoRetryWait}
}

// Execute lists the stadiums of seasonID with the state of their photos. A
// stadium whose file is stored reads as stored whatever its recorded attempts
// say: the disk is the source of truth. An unknown season returns an error
// wrapping football.ErrRecordNotFound.
func (uc ListSeasonStadiumPhotos) Execute(ctx context.Context, seasonID uint) (football.SeasonStadiumPhotos, error) {
	if _, err := uc.r.GetSeasonByID(ctx, seasonID); err != nil {
		return football.SeasonStadiumPhotos{}, err
	}

	photos, err := uc.r.ListSeasonStadiumPhotos(ctx, seasonID)
	if err != nil {
		return football.SeasonStadiumPhotos{}, err
	}

	for i := range photos {
		if uc.store.Exists(photos[i].StadiumID) {
			photos[i].Status = football.PhotoStored
		}
	}

	result := football.SeasonStadiumPhotos{SeasonID: seasonID, Photos: photos}

	run, err := uc.r.GetLastStadiumPhotosRun(ctx, seasonID)

	switch {
	case err == nil:
		result.LastRun = &run
	case !errors.Is(err, football.ErrRecordNotFound):
		return football.SeasonStadiumPhotos{}, err
	}

	return result, nil
}

// Execute records a queued run for seasonID and publishes the command for the
// worker; a stadiumID of zero downloads the photos the season is missing, any
// other downloads that stadium's. An unknown season, or a stadium that played no
// match in it, returns an error wrapping football.ErrRecordNotFound; a stadium
// without a source URL, one wrapping football.ErrInvalidInput; and any stadium
// photos run still active, anywhere, one wrapping football.ErrConflict. When the
// command cannot be published the run is marked as failed.
func (uc RequestStadiumPhotosDownload) Execute(ctx context.Context, seasonID, stadiumID uint) (football.JobRun, error) {
	if _, err := uc.r.GetSeasonByID(ctx, seasonID); err != nil {
		return football.JobRun{}, err
	}

	if stadiumID != 0 {
		if err := uc.checkStadium(ctx, seasonID, stadiumID); err != nil {
			return football.JobRun{}, err
		}
	}

	run, err := uc.r.CreateStadiumPhotosRun(ctx, seasonID)
	if err != nil {
		return football.JobRun{}, err
	}

	if err := uc.p.PublishStadiumPhotosDownloadRequested(ctx, run.RunID, seasonID, stadiumID); err != nil {
		// The detached context lets the run be closed even when ctx is the reason
		// the publish failed; otherwise the unique index would block every run.
		finishErr := uc.r.FinishStadiumPhotosRun(context.WithoutCancel(ctx), run.RunID, football.StadiumPhotosResult{}, "publish command: "+err.Error())

		return football.JobRun{}, errors.Join(err, finishErr)
	}

	return run, nil
}

// Execute downloads the photos of the run's season, or of its one stadium, and
// records the outcome. A run already succeeded (a redelivered command) is left
// alone. A download that fails is recorded on its stadium and counted, not
// returned: only an error that stops the run (the database, a cancelled
// context) is recorded as the run's failure and returned, so the worker retries
// it on the same run.
func (uc RunStadiumPhotosDownload) Execute(ctx context.Context, run event.StadiumPhotosDownloadRun) error {
	previous, err := uc.r.StartJobRun(ctx, run.RunID)
	if err != nil {
		return err
	}

	if previous == football.JobSucceeded {
		return nil
	}

	result, err := uc.download(ctx, run)
	if err != nil {
		finishErr := uc.r.FinishStadiumPhotosRun(context.WithoutCancel(ctx), run.RunID, football.StadiumPhotosResult{}, err.Error())

		return errors.Join(err, finishErr)
	}

	return uc.r.FinishStadiumPhotosRun(ctx, run.RunID, result, "")
}

func (uc RequestStadiumPhotosDownload) checkStadium(ctx context.Context, seasonID, stadiumID uint) error {
	photos, err := uc.r.ListSeasonStadiumPhotos(ctx, seasonID)
	if err != nil {
		return err
	}

	i := slices.IndexFunc(photos, func(p football.StadiumPhoto) bool { return p.StadiumID == stadiumID })
	if i < 0 {
		return football.ErrRecordNotFound
	}

	if photos[i].PhotoURL == "" {
		return fmt.Errorf("%w: stadium %d has no photo source", football.ErrInvalidInput, stadiumID)
	}

	return nil
}

func (uc RunStadiumPhotosDownload) download(ctx context.Context, run event.StadiumPhotosDownloadRun) (football.StadiumPhotosResult, error) {
	var result football.StadiumPhotosResult

	photos, err := uc.r.ListSeasonStadiumPhotos(ctx, run.SeasonID)
	if err != nil {
		return result, err
	}

	for _, photo := range photos {
		if run.StadiumID != 0 && photo.StadiumID != run.StadiumID {
			continue
		}

		if photo.PhotoURL == "" {
			continue
		}

		// A stadium asked for by name is downloaded again even when a photo is
		// stored; a whole season only fills what it is missing.
		if run.StadiumID == 0 && uc.store.Exists(photo.StadiumID) {
			result.Skipped++
			continue
		}

		if err := ctx.Err(); err != nil {
			return result, err
		}

		failure := uc.fetch(ctx, photo)
		if err := uc.r.RecordStadiumPhotoAttempt(ctx, photo.StadiumID, failure); err != nil {
			return result, err
		}

		if failure != "" {
			result.Failed++
		} else {
			result.Downloaded++
		}

		if err := sleep(ctx, uc.pause); err != nil {
			return result, err
		}
	}

	return result, nil
}

// fetch downloads one photo, retrying once when the source rate-limits, and
// returns why it failed, or an empty string.
func (uc RunStadiumPhotosDownload) fetch(ctx context.Context, photo football.StadiumPhoto) string {
	err := uc.store.Download(ctx, photo.StadiumID, photo.PhotoURL)

	if errors.Is(err, football.ErrRateLimited) {
		if sleepErr := sleep(ctx, uc.retryWait); sleepErr != nil {
			return sleepErr.Error()
		}

		err = uc.store.Download(ctx, photo.StadiumID, photo.PhotoURL)
	}

	if err != nil {
		return err.Error()
	}

	return ""
}

// sleep waits d or until ctx is done, returning ctx's error in that case.
func sleep(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}

	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
