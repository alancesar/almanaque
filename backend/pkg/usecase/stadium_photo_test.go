package usecase

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"fifa-dataset/pkg/event"
	"fifa-dataset/pkg/football"
)

type (
	fakePhotoRepo struct {
		seasons   map[uint]bool
		photos    []football.StadiumPhoto
		lastRun   *football.JobRun
		createErr error

		created   []uint
		started   []uint
		previous  football.JobStatus
		attempts  map[uint][]string
		finished  []photoFinish
		recordErr error
	}

	photoFinish struct {
		runID   uint
		result  football.StadiumPhotosResult
		failure string
	}

	fakePhotoStore struct {
		stored    map[uint]bool
		responses map[uint][]error
		calls     []uint
	}

	fakePhotoPublisher struct {
		published [][3]uint
		err       error
	}
)

func (f *fakePhotoRepo) GetSeasonByID(_ context.Context, seasonID uint) (football.Season, error) {
	if !f.seasons[seasonID] {
		return football.Season{}, football.ErrRecordNotFound
	}

	return football.Season{SeasonID: seasonID}, nil
}

func (f *fakePhotoRepo) ListSeasonStadiumPhotos(context.Context, uint) ([]football.StadiumPhoto, error) {
	return append([]football.StadiumPhoto(nil), f.photos...), nil
}

func (f *fakePhotoRepo) GetLastStadiumPhotosRun(context.Context, uint) (football.JobRun, error) {
	if f.lastRun == nil {
		return football.JobRun{}, football.ErrRecordNotFound
	}

	return *f.lastRun, nil
}

func (f *fakePhotoRepo) CreateStadiumPhotosRun(_ context.Context, seasonID uint) (football.JobRun, error) {
	if f.createErr != nil {
		return football.JobRun{}, f.createErr
	}

	f.created = append(f.created, seasonID)

	return football.JobRun{RunID: uint(len(f.created)), SeasonID: seasonID}, nil
}

func (f *fakePhotoRepo) FinishStadiumPhotosRun(_ context.Context, runID uint, result football.StadiumPhotosResult, failure string) error {
	f.finished = append(f.finished, photoFinish{runID, result, failure})

	return nil
}

func (f *fakePhotoRepo) StartJobRun(_ context.Context, runID uint) (football.JobStatus, error) {
	f.started = append(f.started, runID)

	return f.previous, nil
}

func (f *fakePhotoRepo) RecordStadiumPhotoAttempt(_ context.Context, stadiumID uint, failure string) error {
	if f.recordErr != nil {
		return f.recordErr
	}

	if f.attempts == nil {
		f.attempts = map[uint][]string{}
	}

	f.attempts[stadiumID] = append(f.attempts[stadiumID], failure)

	return nil
}

func (f *fakePhotoStore) Exists(stadiumID uint) bool {
	return f.stored[stadiumID]
}

func (f *fakePhotoStore) Download(_ context.Context, stadiumID uint, _ string) error {
	f.calls = append(f.calls, stadiumID)

	responses := f.responses[stadiumID]
	if len(responses) == 0 {
		return nil
	}

	f.responses[stadiumID] = responses[1:]

	return responses[0]
}

func (f *fakePhotoPublisher) PublishStadiumPhotosDownloadRequested(_ context.Context, runID, seasonID, stadiumID uint) error {
	if f.err != nil {
		return f.err
	}

	f.published = append(f.published, [3]uint{runID, seasonID, stadiumID})

	return nil
}

func TestListSeasonStadiumPhotos(t *testing.T) {
	t.Parallel()

	t.Run("the disk decides what is stored", func(t *testing.T) {
		t.Parallel()

		repo := &fakePhotoRepo{
			seasons: map[uint]bool{9: true},
			photos:  photoFixture(),
			lastRun: &football.JobRun{RunID: 4},
		}
		// Stadium 3 failed before but its file is there now (put by hand).
		store := &fakePhotoStore{stored: map[uint]bool{1: true, 3: true}}

		got, err := NewListSeasonStadiumPhotos(repo, store).Execute(t.Context(), 9)
		if err != nil {
			t.Fatalf("Execute: %v", err)
		}

		want := []football.StadiumPhotoStatus{football.PhotoStored, football.PhotoMissing, football.PhotoStored, football.PhotoNoSource}
		for i, photo := range got.Photos {
			if photo.Status != want[i] {
				t.Errorf("stadium %d status = %s, want %s", photo.StadiumID, photo.Status, want[i])
			}
		}

		if got.LastRun == nil || got.LastRun.RunID != 4 {
			t.Errorf("LastRun = %+v, want run 4", got.LastRun)
		}
	})

	t.Run("a season never downloaded has no last run", func(t *testing.T) {
		t.Parallel()

		repo := &fakePhotoRepo{seasons: map[uint]bool{9: true}}

		got, err := NewListSeasonStadiumPhotos(repo, &fakePhotoStore{}).Execute(t.Context(), 9)
		if err != nil || got.LastRun != nil {
			t.Fatalf("got = %+v, err = %v, want no last run", got, err)
		}
	})

	t.Run("an unknown season is not found", func(t *testing.T) {
		t.Parallel()

		_, err := NewListSeasonStadiumPhotos(&fakePhotoRepo{}, &fakePhotoStore{}).Execute(t.Context(), 9)
		if !errors.Is(err, football.ErrRecordNotFound) {
			t.Fatalf("error = %v, want ErrRecordNotFound", err)
		}
	})
}

func TestRequestStadiumPhotosDownload(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		seasonID  uint
		stadiumID uint
		createErr error
		pubErr    error
		wantErr   error
		published [][3]uint
	}{
		{name: "a whole season", seasonID: 9, published: [][3]uint{{1, 9, 0}}},
		{name: "one stadium", seasonID: 9, stadiumID: 2, published: [][3]uint{{1, 9, 2}}},
		{name: "unknown season", seasonID: 8, wantErr: football.ErrRecordNotFound},
		{name: "stadium outside the season", seasonID: 9, stadiumID: 99, wantErr: football.ErrRecordNotFound},
		{name: "stadium without a source", seasonID: 9, stadiumID: 4, wantErr: football.ErrInvalidInput},
		{name: "a run already active", seasonID: 9, createErr: football.ErrConflict, wantErr: football.ErrConflict},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := &fakePhotoRepo{seasons: map[uint]bool{9: true}, photos: photoFixture(), createErr: tt.createErr}
			pub := &fakePhotoPublisher{}

			_, err := NewRequestStadiumPhotosDownload(repo, pub).Execute(t.Context(), tt.seasonID, tt.stadiumID)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}

			if fmt.Sprint(pub.published) != fmt.Sprint(tt.published) {
				t.Errorf("published = %v, want %v", pub.published, tt.published)
			}
		})
	}

	t.Run("a failed publish closes the run", func(t *testing.T) {
		t.Parallel()

		repo := &fakePhotoRepo{seasons: map[uint]bool{9: true}, photos: photoFixture()}
		pubErr := errors.New("broker down")

		_, err := NewRequestStadiumPhotosDownload(repo, &fakePhotoPublisher{err: pubErr}).Execute(t.Context(), 9, 0)
		if !errors.Is(err, pubErr) {
			t.Fatalf("error = %v, want %v", err, pubErr)
		}

		if len(repo.finished) != 1 || repo.finished[0].failure == "" {
			t.Errorf("finished = %+v, want the run closed as failed", repo.finished)
		}
	})
}

func TestRunStadiumPhotosDownload_Season(t *testing.T) {
	t.Parallel()

	repo := &fakePhotoRepo{photos: photoFixture()}
	store := &fakePhotoStore{stored: map[uint]bool{1: true}, responses: map[uint][]error{3: {errors.New("not an image")}}}

	err := runPhotos(t, repo, store, event.StadiumPhotosDownloadRun{RunID: 7, SeasonID: 9})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}

	if fmt.Sprint(store.calls) != "[2 3]" {
		t.Errorf("downloaded %v, want [2 3]", store.calls)
	}

	want := photoFinish{runID: 7, result: football.StadiumPhotosResult{Downloaded: 1, Skipped: 1, Failed: 1}}
	if len(repo.finished) != 1 || repo.finished[0] != want {
		t.Errorf("finished = %+v, want %+v", repo.finished, want)
	}

	if repo.attempts[2][0] != "" || repo.attempts[3][0] != "not an image" {
		t.Errorf("attempts = %v", repo.attempts)
	}
}

func TestRunStadiumPhotosDownload_OneStadium(t *testing.T) {
	t.Parallel()

	repo := &fakePhotoRepo{photos: photoFixture()}
	store := &fakePhotoStore{stored: map[uint]bool{1: true}}

	err := runPhotos(t, repo, store, event.StadiumPhotosDownloadRun{RunID: 7, SeasonID: 9, StadiumID: 1})
	if err != nil || fmt.Sprint(store.calls) != "[1]" {
		t.Fatalf("calls = %v, err = %v, want [1]", store.calls, err)
	}
}

func TestRunStadiumPhotosDownload_RateLimit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		second   error
		wantFail uint
	}{
		{"then succeeds", nil, 0},
		{"then fails", football.ErrRateLimited, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := &fakePhotoRepo{photos: photoFixture()[1:2]}
			store := &fakePhotoStore{responses: map[uint][]error{2: {football.ErrRateLimited, tt.second}}}

			if err := runPhotos(t, repo, store, event.StadiumPhotosDownloadRun{RunID: 7, SeasonID: 9}); err != nil {
				t.Fatalf("Execute: %v", err)
			}

			if fmt.Sprint(store.calls) != "[2 2]" {
				t.Errorf("downloads = %v, want two for stadium 2", store.calls)
			}

			if got := repo.finished[0].result.Failed; got != tt.wantFail {
				t.Errorf("failed = %d, want %d", got, tt.wantFail)
			}
		})
	}
}

func TestRunStadiumPhotosDownload_AlreadySucceeded(t *testing.T) {
	t.Parallel()

	repo := &fakePhotoRepo{photos: photoFixture(), previous: football.JobSucceeded}
	store := &fakePhotoStore{}

	if err := runPhotos(t, repo, store, event.StadiumPhotosDownloadRun{RunID: 7, SeasonID: 9}); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	if len(store.calls) != 0 || len(repo.finished) != 0 {
		t.Errorf("calls = %v, finished = %v, want none", store.calls, repo.finished)
	}
}

func TestRunStadiumPhotosDownload_StoppingError(t *testing.T) {
	t.Parallel()

	dbErr := errors.New("db down")
	repo := &fakePhotoRepo{photos: photoFixture(), recordErr: dbErr}

	err := runPhotos(t, repo, &fakePhotoStore{}, event.StadiumPhotosDownloadRun{RunID: 7, SeasonID: 9})
	if !errors.Is(err, dbErr) {
		t.Fatalf("error = %v, want %v", err, dbErr)
	}

	if len(repo.finished) != 1 || repo.finished[0].failure == "" {
		t.Errorf("finished = %+v, want the run closed as failed", repo.finished)
	}
}

func TestRunStadiumPhotosDownload_CancelledContext(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	repo := &fakePhotoRepo{photos: photoFixture()}
	store := &fakePhotoStore{}

	err := (&RunStadiumPhotosDownload{r: repo, store: store}).Execute(ctx, event.StadiumPhotosDownloadRun{RunID: 7, SeasonID: 9})
	if !errors.Is(err, context.Canceled) || len(store.calls) != 0 {
		t.Fatalf("error = %v, calls = %v, want canceled and no download", err, store.calls)
	}
}

func photoFixture() []football.StadiumPhoto {
	return []football.StadiumPhoto{
		{StadiumID: 1, Name: "Stored", PhotoURL: "https://x/1"},
		{StadiumID: 2, Name: "Missing", PhotoURL: "https://x/2"},
		{StadiumID: 3, Name: "Failed", PhotoURL: "https://x/3", Status: football.PhotoFailed},
		{StadiumID: 4, Name: "No source", Status: football.PhotoNoSource},
	}
}

// runPhotos runs the usecase without pauses: the tests do not wait for the
// rate limit.
func runPhotos(t *testing.T, repo *fakePhotoRepo, store *fakePhotoStore, run event.StadiumPhotosDownloadRun) error {
	t.Helper()

	return (&RunStadiumPhotosDownload{r: repo, store: store}).Execute(t.Context(), run)
}
