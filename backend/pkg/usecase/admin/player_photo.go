package admin

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"almanaque/pkg/apperr"
	"almanaque/pkg/event"
	"almanaque/pkg/job"
)

const (
	// playerPhotoPause keeps a run under Wikimedia's rate limit.
	playerPhotoPause = time.Second

	// playerPhotoRetryWait is how long to wait after a rate-limited answer that
	// does not say, and playerPhotoMaxRetryWait the longest a run waits for one
	// that does: Wikimedia asks for up to ten minutes.
	playerPhotoRetryWait    = 30 * time.Second
	playerPhotoMaxRetryWait = 15 * time.Minute

	// playerPhotoTries is how many times in a row the source can refuse a photo
	// before the run stops.
	playerPhotoTries = 5

	// maxPlayerPhotoFailures caps the failures listed.
	maxPlayerPhotoFailures = 100
)

type (
	// PlayerPhotoStore is where the photos live: it says which ones are stored and
	// downloads one from Wikimedia Commons.
	PlayerPhotoStore interface {
		// HasFIFA reports whether the player's photo from FIFA is stored, which is
		// shown first.
		HasFIFA(playerID uint) bool
		Exists(playerID uint) bool
		// Download stores the photo at url as the player's. A rate-limited source
		// returns an error wrapping apperr.ErrRateLimited.
		Download(ctx context.Context, playerID uint, url string) error
	}

	// PlayerPhotoLister is what GetPlayerPhotosStatus reads.
	PlayerPhotoLister interface {
		ListPlayerPhotos(ctx context.Context) ([]job.PlayerPhoto, error)
		GetLastPlayerPhotosRun(ctx context.Context) (job.Run, error)
	}

	// PlayerPhotoRunRecorder is what RequestPlayerPhotosDownload needs to record
	// the queued run.
	PlayerPhotoRunRecorder interface {
		CreatePlayerPhotosRun(ctx context.Context) (job.Run, error)
		FinishPlayerPhotosRun(ctx context.Context, runID uint, result job.PlayerPhotosResult, failure string) error
	}

	// PlayerPhotoImporter is what ImportPlayerPhotos needs to store the sources
	// and record the queued run.
	PlayerPhotoImporter interface {
		PlayerPhotoRunRecorder
		// SavePlayerPhotoSources stores the sources of the players it knows and
		// returns how many those are.
		SavePlayerPhotoSources(ctx context.Context, sources []job.PlayerPhotoSource) (uint, error)
	}

	// PlayerPhotosDownloadPublisher publishes commands requesting the download of
	// the player photos.
	PlayerPhotosDownloadPublisher interface {
		PublishPlayerPhotosDownloadRequested(ctx context.Context, runID uint) error
	}

	// PlayerPhotoRunStore is what RunPlayerPhotosDownload needs to report on a run
	// besides the photo store itself.
	PlayerPhotoRunStore interface {
		StartJobRun(ctx context.Context, runID uint) (job.Status, error)
		ListPlayerPhotos(ctx context.Context) ([]job.PlayerPhoto, error)
		RecordPlayerPhotoAttempt(ctx context.Context, playerID uint, url, failure string) error
		FinishPlayerPhotosRun(ctx context.Context, runID uint, result job.PlayerPhotosResult, failure string) error
	}

	// GetPlayerPhotosStatus counts the players by photo and gives the last
	// download run.
	GetPlayerPhotosStatus struct {
		r     PlayerPhotoLister
		store PlayerPhotoStore
	}

	// ImportPlayerPhotos stores the photo sources of a CSV and queues their
	// download for the worker.
	ImportPlayerPhotos struct {
		r PlayerPhotoImporter
		p PlayerPhotosDownloadPublisher
	}

	// RequestPlayerPhotosDownload queues the download of the photos not stored yet
	// for the worker.
	RequestPlayerPhotosDownload struct {
		r PlayerPhotoRunRecorder
		p PlayerPhotosDownloadPublisher
	}

	// RunPlayerPhotosDownload is the worker side: it downloads the photos of a
	// queued run and records the outcome on the run and on each player.
	RunPlayerPhotosDownload struct {
		r         PlayerPhotoRunStore
		store     PlayerPhotoStore
		pause     time.Duration
		retryWait time.Duration
	}
)

// NewGetPlayerPhotosStatus wires a GetPlayerPhotosStatus from its repository and
// photo store.
func NewGetPlayerPhotosStatus(r PlayerPhotoLister, store PlayerPhotoStore) *GetPlayerPhotosStatus {
	return &GetPlayerPhotosStatus{r: r, store: store}
}

// NewImportPlayerPhotos wires an ImportPlayerPhotos from its repository and
// command publisher.
func NewImportPlayerPhotos(r PlayerPhotoImporter, p PlayerPhotosDownloadPublisher) *ImportPlayerPhotos {
	return &ImportPlayerPhotos{r: r, p: p}
}

// NewRequestPlayerPhotosDownload wires a RequestPlayerPhotosDownload from its
// repository and command publisher.
func NewRequestPlayerPhotosDownload(r PlayerPhotoRunRecorder, p PlayerPhotosDownloadPublisher) *RequestPlayerPhotosDownload {
	return &RequestPlayerPhotosDownload{r: r, p: p}
}

// NewRunPlayerPhotosDownload wires a RunPlayerPhotosDownload from its repository
// and photo store, pausing between downloads to respect the source's rate limit.
func NewRunPlayerPhotosDownload(r PlayerPhotoRunStore, store PlayerPhotoStore) *RunPlayerPhotosDownload {
	return &RunPlayerPhotosDownload{r: r, store: store, pause: playerPhotoPause, retryWait: playerPhotoRetryWait}
}

// Execute counts the stored players by photo. A photo whose file is gone reads as
// pending whatever the database says: the disk is the source of truth.
func (uc GetPlayerPhotosStatus) Execute(ctx context.Context) (job.PlayerPhotosStatus, error) {
	photos, err := uc.r.ListPlayerPhotos(ctx)
	if err != nil {
		return job.PlayerPhotosStatus{}, err
	}

	status := job.PlayerPhotosStatus{Failures: []job.PlayerPhotoFailure{}}

	for _, photo := range photos {
		switch {
		case uc.store.HasFIFA(photo.PlayerID):
			status.FIFA++
		case photo.URL == "":
			status.NoSource++
		case photo.Downloaded && uc.store.Exists(photo.PlayerID):
			status.Commons++
		case photo.Error == "":
			status.Pending++
		default:
			status.Failed++

			if len(status.Failures) < maxPlayerPhotoFailures {
				status.Failures = append(status.Failures, job.PlayerPhotoFailure{PlayerID: photo.PlayerID, Name: photo.Name, Error: photo.Error})
			}
		}
	}

	run, err := uc.r.GetLastPlayerPhotosRun(ctx)

	switch {
	case err == nil:
		status.LastRun = &run
	case !errors.Is(err, apperr.ErrRecordNotFound):
		return job.PlayerPhotosStatus{}, err
	}

	return status, nil
}

// Execute stores the photo sources of the CSV and queues the download of the ones
// not stored yet. The players that are not in the file keep the photo they have. A
// file with anything wrong, or with no player that is known, returns an error
// wrapping apperr.ErrInvalidInput and changes nothing; a player photos run still
// active, one wrapping apperr.ErrConflict.
func (uc ImportPlayerPhotos) Execute(ctx context.Context, file io.Reader) (job.PlayerPhotosImport, error) {
	sources, err := parsePlayerPhotos(file)
	if err != nil {
		return job.PlayerPhotosImport{}, err
	}

	// The run comes first so that no other is active while the sources change.
	run, err := uc.r.CreatePlayerPhotosRun(ctx)
	if err != nil {
		return job.PlayerPhotosImport{}, err
	}

	players, err := uc.r.SavePlayerPhotoSources(ctx, sources)
	if err == nil && players == 0 {
		err = fmt.Errorf("%w: none of the file's players is in player_metadata", apperr.ErrInvalidInput)
	}

	if err != nil {
		return job.PlayerPhotosImport{}, errors.Join(err, failPlayerPhotosRun(ctx, uc.r, run.RunID, "store the sources: "+err.Error()))
	}

	if err := publishPlayerPhotosRun(ctx, uc.r, uc.p, run.RunID); err != nil {
		return job.PlayerPhotosImport{}, err
	}

	return job.PlayerPhotosImport{Run: run, Players: players, Unknown: uint(len(sources)) - players}, nil
}

// Execute records a queued run and publishes the command for the worker. A player
// photos run still active returns an error wrapping apperr.ErrConflict. When the
// command cannot be published the run is marked as failed.
func (uc RequestPlayerPhotosDownload) Execute(ctx context.Context) (job.Run, error) {
	run, err := uc.r.CreatePlayerPhotosRun(ctx)
	if err != nil {
		return job.Run{}, err
	}

	if err := publishPlayerPhotosRun(ctx, uc.r, uc.p, run.RunID); err != nil {
		return job.Run{}, err
	}

	return run, nil
}

// Execute downloads the photos not stored yet and records the outcome. A run
// already succeeded (a redelivered command) is left alone. A download that fails is
// recorded on its player and counted, not returned: only an error that stops the
// run (the database, a cancelled context) is recorded as the run's failure and
// returned, so the worker retries it on the same run, from where it stopped.
func (uc RunPlayerPhotosDownload) Execute(ctx context.Context, run event.PlayerPhotosDownloadRun) error {
	previous, err := uc.r.StartJobRun(ctx, run.RunID)
	if err != nil {
		return err
	}

	if previous == job.Succeeded {
		return nil
	}

	result, err := uc.download(ctx)
	if err != nil {
		finishErr := uc.r.FinishPlayerPhotosRun(context.WithoutCancel(ctx), run.RunID, job.PlayerPhotosResult{}, err.Error())

		return errors.Join(err, finishErr)
	}

	return uc.r.FinishPlayerPhotosRun(ctx, run.RunID, result, "")
}

func (uc RunPlayerPhotosDownload) download(ctx context.Context) (job.PlayerPhotosResult, error) {
	var result job.PlayerPhotosResult

	photos, err := uc.r.ListPlayerPhotos(ctx)
	if err != nil {
		return result, err
	}

	for _, photo := range photos {
		if photo.URL == "" {
			continue
		}

		if uc.store.HasFIFA(photo.PlayerID) || photo.Downloaded && uc.store.Exists(photo.PlayerID) {
			result.Skipped++
			continue
		}

		downloadErr := uc.fetch(ctx, photo)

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

		if err := uc.r.RecordPlayerPhotoAttempt(ctx, photo.PlayerID, photo.URL, failure); err != nil {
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

// fetch downloads one photo, waiting as long as the source asks when it
// rate-limits. The error still wraps apperr.ErrRateLimited when it kept refusing.
func (uc RunPlayerPhotosDownload) fetch(ctx context.Context, photo job.PlayerPhoto) error {
	for try := 1; ; try++ {
		err := uc.store.Download(ctx, photo.PlayerID, photo.URL)
		if !errors.Is(err, apperr.ErrRateLimited) || try == playerPhotoTries {
			return err
		}

		wait := uc.retryWait

		var limit apperr.RateLimitError
		if errors.As(err, &limit) && limit.RetryAfter > 0 {
			wait = min(limit.RetryAfter, playerPhotoMaxRetryWait)
		}

		if err := sleep(ctx, wait); err != nil {
			return err
		}
	}
}

func publishPlayerPhotosRun(ctx context.Context, r PlayerPhotoRunRecorder, p PlayerPhotosDownloadPublisher, runID uint) error {
	if err := p.PublishPlayerPhotosDownloadRequested(ctx, runID); err != nil {
		return errors.Join(err, failPlayerPhotosRun(ctx, r, runID, "publish command: "+err.Error()))
	}

	return nil
}

// failPlayerPhotosRun closes a run that will not reach the worker; otherwise the
// unique index would block every run. The detached context lets it be closed even
// when ctx is the reason it failed.
func failPlayerPhotosRun(ctx context.Context, r PlayerPhotoRunRecorder, runID uint, failure string) error {
	return r.FinishPlayerPhotosRun(context.WithoutCancel(ctx), runID, job.PlayerPhotosResult{}, failure)
}
