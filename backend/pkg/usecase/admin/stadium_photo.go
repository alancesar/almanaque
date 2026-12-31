package admin

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"almanaque/pkg/apperr"
	"almanaque/pkg/event"
	"almanaque/pkg/football"
	"almanaque/pkg/job"
)

const (
	// stadiumPhotoPause keeps a run under the photo source's rate limit.
	stadiumPhotoPause = time.Second
)

type (
	// StadiumPhotoStore is where the photos live: it says whether one is
	// stored and downloads one from its source.
	StadiumPhotoStore interface {
		Exists(stadiumID uint) bool
		// Download stores the photo at url as the stadium's. A rate-limited
		// source returns an error wrapping apperr.ErrRateLimited.
		Download(ctx context.Context, stadiumID uint, url string) error
	}

	// StadiumPhotoLister is what ListSeasonStadiumPhotos reads.
	StadiumPhotoLister interface {
		GetSeasonByID(ctx context.Context, seasonID uint) (football.Season, error)
		ListSeasonStadiumPhotos(ctx context.Context, seasonID uint) ([]job.StadiumPhoto, error)
		GetLastStadiumPhotosRun(ctx context.Context, seasonID uint) (job.Run, error)
	}

	// StadiumPhotoRunRecorder is what RequestStadiumPhotosDownload needs to
	// validate its target and record the queued run.
	StadiumPhotoRunRecorder interface {
		GetSeasonByID(ctx context.Context, seasonID uint) (football.Season, error)
		ListSeasonStadiumPhotos(ctx context.Context, seasonID uint) ([]job.StadiumPhoto, error)
		CreateStadiumPhotosRun(ctx context.Context, seasonID uint) (job.Run, error)
		FinishStadiumPhotosRun(ctx context.Context, runID uint, result job.StadiumPhotosResult, failure string) error
	}

	// StadiumPhotosDownloadPublisher publishes commands requesting the download
	// of a season's stadium photos.
	StadiumPhotosDownloadPublisher interface {
		PublishStadiumPhotosDownloadRequested(ctx context.Context, runID, seasonID, stadiumID uint) error
	}

	// StadiumPhotoRunStore is what RunStadiumPhotosDownload needs to report on a
	// run besides the photo store itself.
	StadiumPhotoRunStore interface {
		StartJobRun(ctx context.Context, runID uint) (job.Status, error)
		ListStadiumPhotos(ctx context.Context) ([]job.StadiumPhoto, error)
		ListSeasonStadiumPhotos(ctx context.Context, seasonID uint) ([]job.StadiumPhoto, error)
		RecordStadiumPhotoAttempt(ctx context.Context, stadiumID uint, failure string) error
		FinishStadiumPhotosRun(ctx context.Context, runID uint, result job.StadiumPhotosResult, failure string) error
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
	return &RunStadiumPhotosDownload{r: r, store: store, pause: stadiumPhotoPause, retryWait: photoRetryWait}
}

// Execute lists the stadiums of seasonID with the state of their photos. A photo
// that was downloaded reads as stored while its file is there, whatever the last
// attempt says: the disk is the source of truth. An unknown season returns an error
// wrapping apperr.ErrRecordNotFound.
func (uc ListSeasonStadiumPhotos) Execute(ctx context.Context, seasonID uint) (job.SeasonStadiumPhotos, error) {
	if _, err := uc.r.GetSeasonByID(ctx, seasonID); err != nil {
		return job.SeasonStadiumPhotos{}, err
	}

	photos, err := uc.r.ListSeasonStadiumPhotos(ctx, seasonID)
	if err != nil {
		return job.SeasonStadiumPhotos{}, err
	}

	for i := range photos {
		if photos[i].Downloaded && uc.store.Exists(photos[i].StadiumID) {
			photos[i].Status = job.PhotoStored
		}
	}

	result := job.SeasonStadiumPhotos{SeasonID: seasonID, Photos: photos}

	run, err := uc.r.GetLastStadiumPhotosRun(ctx, seasonID)

	switch {
	case err == nil:
		result.LastRun = &run
	case !errors.Is(err, apperr.ErrRecordNotFound):
		return job.SeasonStadiumPhotos{}, err
	}

	return result, nil
}

// Execute records a queued run for seasonID and publishes the command for the
// worker; a stadiumID of zero downloads the photos the season is missing, any
// other downloads that stadium's. An unknown season, or a stadium that played no
// match in it, returns an error wrapping apperr.ErrRecordNotFound; a stadium
// without a source URL, one wrapping apperr.ErrInvalidInput; and any stadium
// photos run still active, anywhere, one wrapping apperr.ErrConflict. When the
// command cannot be published the run is marked as failed.
func (uc RequestStadiumPhotosDownload) Execute(ctx context.Context, seasonID, stadiumID uint) (job.Run, error) {
	if _, err := uc.r.GetSeasonByID(ctx, seasonID); err != nil {
		return job.Run{}, err
	}

	if stadiumID != 0 {
		if err := uc.checkStadium(ctx, seasonID, stadiumID); err != nil {
			return job.Run{}, err
		}
	}

	run, err := uc.r.CreateStadiumPhotosRun(ctx, seasonID)
	if err != nil {
		return job.Run{}, err
	}

	if err := uc.p.PublishStadiumPhotosDownloadRequested(ctx, run.RunID, seasonID, stadiumID); err != nil {
		// The detached context lets the run be closed even when ctx is the reason
		// the publish failed; otherwise the unique index would block every run.
		finishErr := uc.r.FinishStadiumPhotosRun(context.WithoutCancel(ctx), run.RunID, job.StadiumPhotosResult{}, "publish command: "+err.Error())

		return job.Run{}, errors.Join(err, finishErr)
	}

	return run, nil
}

// Execute downloads the photos of the run's season, of its one stadium, or of
// every stadium when it has neither, and records the outcome. A run already succeeded (a redelivered command) is left
// alone. A download that fails is recorded on its stadium and counted, not
// returned: only an error that stops the run (the database, a cancelled
// context) is recorded as the run's failure and returned, so the worker retries
// it on the same run.
func (uc RunStadiumPhotosDownload) Execute(ctx context.Context, run event.StadiumPhotosDownloadRun) error {
	previous, err := uc.r.StartJobRun(ctx, run.RunID)
	if err != nil {
		return err
	}

	if previous == job.Succeeded {
		return nil
	}

	result, err := uc.download(ctx, run)
	if err != nil {
		finishErr := uc.r.FinishStadiumPhotosRun(context.WithoutCancel(ctx), run.RunID, job.StadiumPhotosResult{}, err.Error())

		return errors.Join(err, finishErr)
	}

	return uc.r.FinishStadiumPhotosRun(ctx, run.RunID, result, "")
}

func (uc RequestStadiumPhotosDownload) checkStadium(ctx context.Context, seasonID, stadiumID uint) error {
	photos, err := uc.r.ListSeasonStadiumPhotos(ctx, seasonID)
	if err != nil {
		return err
	}

	i := slices.IndexFunc(photos, func(p job.StadiumPhoto) bool { return p.StadiumID == stadiumID })
	if i < 0 {
		return apperr.ErrRecordNotFound
	}

	if photos[i].PhotoURL == "" {
		return fmt.Errorf("%w: stadium %d has no photo source", apperr.ErrInvalidInput, stadiumID)
	}

	return nil
}

func (uc RunStadiumPhotosDownload) download(ctx context.Context, run event.StadiumPhotosDownloadRun) (job.StadiumPhotosResult, error) {
	var result job.StadiumPhotosResult

	photos, err := uc.list(ctx, run)
	if err != nil {
		return result, err
	}

	for _, photo := range photos {
		// A stadium asked for by name is downloaded again even when a photo is
		// stored; a whole season only fills what it is missing.
		if run.StadiumID == 0 && photo.Downloaded && uc.store.Exists(photo.StadiumID) {
			result.Skipped++
			continue
		}

		if err := ctx.Err(); err != nil {
			return result, err
		}

		downloadErr := fetchPhoto(ctx, uc.retryWait, func() error { return uc.store.Download(ctx, photo.StadiumID, photo.PhotoURL) })

		// Neither is about the photo: it stays pending.
		if err := ctx.Err(); err != nil {
			return result, err
		}

		if errors.Is(downloadErr, apperr.ErrRateLimited) {
			result.RateLimited = true
			return result, nil
		}

		failure := ""
		if downloadErr != nil {
			failure = downloadErr.Error()
		}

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

// list returns the photos the run is about: the ones with a source.
func (uc RunStadiumPhotosDownload) list(ctx context.Context, run event.StadiumPhotosDownloadRun) ([]job.StadiumPhoto, error) {
	var (
		photos []job.StadiumPhoto
		err    error
	)

	if run.SeasonID == 0 {
		photos, err = uc.r.ListStadiumPhotos(ctx)
	} else {
		photos, err = uc.r.ListSeasonStadiumPhotos(ctx, run.SeasonID)
	}

	return slices.DeleteFunc(photos, func(p job.StadiumPhoto) bool {
		return p.PhotoURL == "" || run.StadiumID != 0 && p.StadiumID != run.StadiumID
	}), err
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
