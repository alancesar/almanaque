package admin

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"almanaque/pkg/apperr"
	"almanaque/pkg/event"
	"almanaque/pkg/football"
	"almanaque/pkg/job"
)

const (
	photosHeader = "player_id,image_url,source_url,author,license,license_url\n"
	photosImage  = "https://upload.wikimedia.org/a.jpg"
	photosPage   = "https://commons.wikimedia.org/wiki/File:A.jpg"
	photosRow    = "1," + photosImage + "," + photosPage + ",Harry Pot,CC BY 2.0,https://creativecommons.org/licenses/by/2.0\n"
)

type (
	fakePlayerPhotoRepo struct {
		photos    []job.PlayerPhoto
		lastRun   *job.Run
		previous  job.Status
		known     uint
		createErr error
		saveErr   error

		created  int
		saved    []job.PlayerPhotoSource
		attempts map[uint]string
		results  []job.PlayerPhotosResult
		failures []string
	}

	fakePlayerPhotoStore struct {
		fifa      map[uint]bool
		stored    map[uint]bool
		responses map[uint][]error
		calls     []uint
		cancel    context.CancelFunc
	}

	fakePlayerPhotoPublisher struct {
		published []uint
		err       error
	}
)

func (f *fakePlayerPhotoRepo) ListPlayerPhotos(context.Context) ([]job.PlayerPhoto, error) {
	return f.photos, nil
}

func (f *fakePlayerPhotoRepo) GetLastPlayerPhotosRun(context.Context) (job.Run, error) {
	if f.lastRun == nil {
		return job.Run{}, apperr.ErrRecordNotFound
	}

	return *f.lastRun, nil
}

func (f *fakePlayerPhotoRepo) CreatePlayerPhotosRun(context.Context) (job.Run, error) {
	if f.createErr != nil {
		return job.Run{}, f.createErr
	}

	f.created++

	return job.Run{RunID: 7}, nil
}

func (f *fakePlayerPhotoRepo) SavePlayerPhotoSources(_ context.Context, sources []job.PlayerPhotoSource) (uint, error) {
	f.saved = sources

	return f.known, f.saveErr
}

func (f *fakePlayerPhotoRepo) StartJobRun(context.Context, uint) (job.Status, error) {
	return f.previous, nil
}

func (f *fakePlayerPhotoRepo) RecordPlayerPhotoAttempt(_ context.Context, playerID uint, _, failure string) error {
	if f.attempts == nil {
		f.attempts = map[uint]string{}
	}

	f.attempts[playerID] = failure

	return nil
}

func (f *fakePlayerPhotoRepo) FinishPlayerPhotosRun(_ context.Context, _ uint, result job.PlayerPhotosResult, failure string) error {
	f.results = append(f.results, result)
	f.failures = append(f.failures, failure)

	return nil
}

func (f *fakePlayerPhotoStore) HasFIFA(playerID uint) bool { return f.fifa[playerID] }

func (f *fakePlayerPhotoStore) Exists(playerID uint) bool { return f.stored[playerID] }

func (f *fakePlayerPhotoStore) Download(ctx context.Context, playerID uint, _ string) error {
	f.calls = append(f.calls, playerID)

	if f.cancel != nil {
		f.cancel()
		return ctx.Err()
	}

	responses := f.responses[playerID]
	if len(responses) == 0 {
		return nil
	}

	f.responses[playerID] = responses[1:]

	return responses[0]
}

func (f *fakePlayerPhotoPublisher) PublishPlayerPhotosDownloadRequested(_ context.Context, runID uint) error {
	f.published = append(f.published, runID)

	return f.err
}

func TestGetPlayerPhotosStatus(t *testing.T) {
	t.Parallel()

	repo := &fakePlayerPhotoRepo{lastRun: &job.Run{RunID: 3}, photos: []job.PlayerPhoto{
		{PlayerID: 1, URL: "u", Error: "x"},       // FIFA's comes first
		{PlayerID: 2, URL: "u", Downloaded: true}, // stored
		{PlayerID: 3, URL: "u", Downloaded: true}, // its file is gone
		{PlayerID: 4, URL: "new"},                 // the file is of the photo before
		{PlayerID: 5, URL: "u", Error: "404", Name: "Pelé"},
		{PlayerID: 6},
	}}
	store := &fakePlayerPhotoStore{fifa: map[uint]bool{1: true}, stored: map[uint]bool{2: true, 4: true}}

	got, err := NewGetPlayerPhotosStatus(repo, store).Execute(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	if got.FIFA != 1 || got.Commons != 1 || got.Pending != 2 || got.Failed != 1 || got.NoSource != 1 || got.LastRun == nil {
		t.Errorf("status = %+v", got)
	}

	if want := []job.PlayerPhotoFailure{{PlayerID: 5, Name: "Pelé", Error: "404"}}; !slices.Equal(got.Failures, want) {
		t.Errorf("failures = %+v, want %+v", got.Failures, want)
	}
}

func TestImportPlayerPhotos(t *testing.T) {
	t.Parallel()

	t.Run("stores the sources and queues the download", func(t *testing.T) {
		t.Parallel()

		repo, publisher := &fakePlayerPhotoRepo{known: 2}, &fakePlayerPhotoPublisher{}

		got, err := NewImportPlayerPhotos(repo, publisher).Execute(t.Context(),
			strings.NewReader("\ufeff"+photosHeader+photosRow+"2,"+photosImage+","+photosPage+",,Public domain,\n3,,,,,\n"))
		if err != nil {
			t.Fatal(err)
		}

		want := []job.PlayerPhotoSource{
			{PlayerID: 1, URL: photosImage, Credit: football.PhotoCredit{
				Author: "Harry Pot", SourceURL: photosPage, License: "CC BY 2.0", LicenseURL: "https://creativecommons.org/licenses/by/2.0",
			}},
			{PlayerID: 2, URL: photosImage, Credit: football.PhotoCredit{SourceURL: photosPage, License: "Public domain"}},
			{PlayerID: 3},
		}
		if !slices.Equal(repo.saved, want) {
			t.Errorf("saved = %+v, want %+v", repo.saved, want)
		}

		if got.Run.RunID != 7 || got.Players != 2 || got.Unknown != 1 || !slices.Equal(publisher.published, []uint{7}) {
			t.Errorf("got %+v, published %v", got, publisher.published)
		}
	})
}

func TestImportPlayerPhotos_RefusesTheFile(t *testing.T) {
	t.Parallel()

	for name, tt := range map[string]struct{ file, want string }{
		"empty":                 {"", "header"},
		"no rows":               {photosHeader, "no players"},
		"missing column":        {"player_id,image_url\n1,x\n", `"source_url"`},
		"wrong number of cells": {photosHeader + "1,x\n", "line 2"},
		"bad ID":                {photosHeader + photosRow + strings.Replace(photosRow, "1,", "x,", 1), "line 3"},
		"repeated player":       {photosHeader + photosRow + photosRow, "twice"},
		"image elsewhere":       {photosHeader + strings.Replace(photosRow, "upload.wikimedia.org", "169.254.169.254", 1), "image_url"},
		"image over http":       {photosHeader + strings.Replace(photosRow, "https://upload", "http://upload", 1), "image_url"},
		"image on a port":       {photosHeader + strings.Replace(photosRow, "wikimedia.org/a", "wikimedia.org:22/a", 1), "image_url"},
		"page elsewhere":        {photosHeader + strings.Replace(photosRow, "commons.wikimedia.org", "evil.test", 1), "source_url"},
		"no license":            {photosHeader + strings.Replace(photosRow, "CC BY 2.0", "", 1), "license is empty"},
		"license as a script":   {photosHeader + strings.Replace(photosRow, "https://creativecommons.org/licenses/by/2.0", "javascript:alert(1)", 1), "license_url"},
		"not UTF-8":             {photosHeader + strings.Replace(photosRow, "CC BY 2.0", "Jos\xe9", 1), "line 2: license is not UTF-8"},
		"zero byte":             {photosHeader + strings.Replace(photosRow, "CC BY 2.0", "CC\x00", 1), "line 2: license is not UTF-8"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			repo := &fakePlayerPhotoRepo{known: 1}

			_, err := NewImportPlayerPhotos(repo, &fakePlayerPhotoPublisher{}).Execute(t.Context(), strings.NewReader(tt.file))
			if !errors.Is(err, apperr.ErrInvalidInput) || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("err = %v, want invalid input about %q", err, tt.want)
			}

			if repo.created != 0 || repo.saved != nil {
				t.Error("a refused file changed something")
			}
		})
	}
}

func TestImportPlayerPhotos_Fails(t *testing.T) {
	t.Parallel()

	t.Run("a run still active keeps the sources", func(t *testing.T) {
		t.Parallel()

		repo := &fakePlayerPhotoRepo{createErr: apperr.ErrConflict}
		if _, err := NewImportPlayerPhotos(repo, &fakePlayerPhotoPublisher{}).Execute(t.Context(), strings.NewReader(photosHeader+photosRow)); !errors.Is(err, apperr.ErrConflict) {
			t.Errorf("err = %v, want a conflict", err)
		}

		if repo.saved != nil {
			t.Error("the sources changed under an active run")
		}
	})

	boom := errors.New("boom")

	for name, tt := range map[string]struct {
		repo       fakePlayerPhotoRepo
		publishErr error
		want       error
	}{
		"no player is known":    {want: apperr.ErrInvalidInput},
		"the database fails":    {repo: fakePlayerPhotoRepo{saveErr: boom}, want: boom},
		"the publisher is down": {repo: fakePlayerPhotoRepo{known: 1}, publishErr: boom, want: boom},
	} {
		t.Run(name+" and the run is closed", func(t *testing.T) {
			t.Parallel()

			repo := tt.repo
			if _, err := NewImportPlayerPhotos(&repo, &fakePlayerPhotoPublisher{err: tt.publishErr}).Execute(t.Context(), strings.NewReader(photosHeader+photosRow)); !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}

			if len(repo.failures) != 1 || repo.failures[0] == "" {
				t.Errorf("failures = %q, want the run closed as failed", repo.failures)
			}
		})
	}
}

func TestRequestPlayerPhotosDownload(t *testing.T) {
	t.Parallel()

	repo, publisher := &fakePlayerPhotoRepo{}, &fakePlayerPhotoPublisher{}

	run, err := NewRequestPlayerPhotosDownload(repo, publisher).Execute(t.Context())
	if err != nil || run.RunID != 7 || !slices.Equal(publisher.published, []uint{7}) {
		t.Errorf("run = %+v, err = %v, published %v", run, err, publisher.published)
	}
}

func TestRunPlayerPhotosDownload(t *testing.T) {
	t.Parallel()

	limited := apperr.RateLimitError{RetryAfter: time.Millisecond}

	t.Run("downloads what is missing, waits when told and goes on after a failure", func(t *testing.T) {
		t.Parallel()

		repo := &fakePlayerPhotoRepo{photos: playerPhotoFixture()}
		store := partlyStored(map[uint][]error{3: {limited, limited}, 5: {errors.New("404")}})

		if err := runDownload(t.Context(), repo, store); err != nil {
			t.Fatal(err)
		}

		if want := []uint{3, 3, 3, 5, 6}; !slices.Equal(store.calls, want) {
			t.Errorf("downloads = %v, want %v", store.calls, want)
		}

		if want := (job.PlayerPhotosResult{Downloaded: 2, Skipped: 2, Failed: 1}); len(repo.results) != 1 || repo.results[0] != want {
			t.Errorf("results = %+v, want %+v", repo.results, want)
		}

		if len(repo.attempts) != 3 || repo.attempts[3] != "" || repo.attempts[5] != "404" {
			t.Errorf("attempts = %v", repo.attempts)
		}
	})

	t.Run("stops when the source keeps refusing, leaving the rest pending", func(t *testing.T) {
		t.Parallel()

		repo := &fakePlayerPhotoRepo{photos: playerPhotoFixture()}
		store := partlyStored(map[uint][]error{5: slices.Repeat([]error{limited}, playerPhotoTries)})

		if err := runDownload(t.Context(), repo, store); err != nil {
			t.Fatal(err)
		}

		if want := (job.PlayerPhotosResult{Downloaded: 1, Skipped: 2, RateLimited: true}); repo.results[0] != want || repo.failures[0] != "" {
			t.Errorf("result = %+v, %q, want %+v", repo.results[0], repo.failures[0], want)
		}

		if _, tried := repo.attempts[5]; tried || slices.Contains(store.calls, 6) {
			t.Errorf("attempts = %v, downloads = %v, want 5 untouched and 6 not tried", repo.attempts, store.calls)
		}
	})
}

func TestRunPlayerPhotosDownload_StoppedOrRedelivered(t *testing.T) {
	t.Parallel()

	t.Run("a stop is not the photo's failure", func(t *testing.T) {
		t.Parallel()

		ctx, cancel := context.WithCancel(t.Context())
		repo := &fakePlayerPhotoRepo{photos: playerPhotoFixture()}
		store := partlyStored(nil)
		store.cancel = cancel

		if err := runDownload(ctx, repo, store); !errors.Is(err, context.Canceled) {
			t.Errorf("err = %v, want canceled", err)
		}

		if len(repo.attempts) != 0 || len(repo.failures) != 1 || repo.failures[0] == "" {
			t.Errorf("attempts = %v, failures = %q", repo.attempts, repo.failures)
		}
	})

	t.Run("a redelivered command does nothing", func(t *testing.T) {
		t.Parallel()

		repo, store := &fakePlayerPhotoRepo{photos: playerPhotoFixture(), previous: job.Succeeded}, partlyStored(nil)
		if err := runDownload(t.Context(), repo, store); err != nil || len(store.calls) != 0 || len(repo.results) != 0 {
			t.Errorf("err = %v, downloads = %v", err, store.calls)
		}
	})
}

func playerPhotoFixture() []job.PlayerPhoto {
	return []job.PlayerPhoto{
		{PlayerID: 1, URL: "u"},                   // has FIFA's
		{PlayerID: 2, URL: "u", Downloaded: true}, // stored
		{PlayerID: 3, URL: "new"},                 // the file is of the photo before
		{PlayerID: 4},
		{PlayerID: 5, URL: "u", Error: "404"},
		{PlayerID: 6, URL: "u"},
	}
}

func partlyStored(responses map[uint][]error) *fakePlayerPhotoStore {
	return &fakePlayerPhotoStore{fifa: map[uint]bool{1: true}, stored: map[uint]bool{2: true, 3: true}, responses: responses}
}

func runDownload(ctx context.Context, repo *fakePlayerPhotoRepo, store *fakePlayerPhotoStore) error {
	return RunPlayerPhotosDownload{r: repo, store: store}.Execute(ctx, event.PlayerPhotosDownloadRun{RunID: 7})
}
