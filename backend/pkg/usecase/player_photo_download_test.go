package usecase

import (
	"context"
	"errors"
	"slices"
	"testing"

	"almanaque/pkg/football"
)

type (
	fakePlayerPhotoFiles struct {
		stored    map[uint]bool
		downloads []string
		err       error
	}

	fakePlayerPhotoMarker struct {
		guids map[uint]string
	}

	fakePlayerPhotoObserver struct {
		results []string
	}

	playerPhotoCase struct {
		uc       *FetchPlayerPhoto
		files    *fakePlayerPhotoFiles
		marker   *fakePlayerPhotoMarker
		observer *fakePlayerPhotoObserver
	}
)

// newPlayerPhotoCase wires a FetchPlayerPhoto over fakes where player 7's
// file is stored or not, and the marker holds markedGUID for them (none if
// empty).
func newPlayerPhotoCase(stored bool, markedGUID string) playerPhotoCase {
	files := &fakePlayerPhotoFiles{stored: map[uint]bool{7: stored}}
	marker := &fakePlayerPhotoMarker{guids: map[uint]string{}}
	observer := &fakePlayerPhotoObserver{}

	if markedGUID != "" {
		marker.guids[7] = markedGUID
	}

	return playerPhotoCase{
		uc:       NewFetchPlayerPhoto(files, marker).WithObserver(observer),
		files:    files,
		marker:   marker,
		observer: observer,
	}
}

func (f *fakePlayerPhotoFiles) Exists(playerID uint) bool {
	return f.stored[playerID]
}

func (f *fakePlayerPhotoFiles) Download(_ context.Context, playerID uint, url string) error {
	if f.err != nil {
		return f.err
	}

	f.stored[playerID] = true
	f.downloads = append(f.downloads, url)

	return nil
}

func (f *fakePlayerPhotoMarker) DownloadedGUID(_ context.Context, playerID uint) (string, bool) {
	guid, ok := f.guids[playerID]

	return guid, ok
}

func (f *fakePlayerPhotoMarker) MarkDownloaded(_ context.Context, playerID uint, guid string) {
	f.guids[playerID] = guid
}

func (f *fakePlayerPhotoObserver) Observe(result string) {
	f.results = append(f.results, result)
}

func TestFetchPlayerPhoto_DownloadsAMissingPhotoAndRecordsItsGUID(t *testing.T) {
	t.Parallel()

	c := newPlayerPhotoCase(false, "")

	if err := c.uc.Execute(t.Context(), playerPhotoFixture("A")); err != nil {
		t.Fatal(err)
	}

	if len(c.files.downloads) != 1 || c.marker.guids[7] != "A" {
		t.Fatalf("downloads = %v, marker = %q, want one download and GUID A", c.files.downloads, c.marker.guids[7])
	}

	if !slices.Equal(c.observer.results, []string{PlayerPhotoDownloaded}) {
		t.Fatalf("results = %v", c.observer.results)
	}
}

func TestFetchPlayerPhoto_SkipsAStoredPhotoWithTheDownloadedGUID(t *testing.T) {
	t.Parallel()

	c := newPlayerPhotoCase(true, "A")

	if err := c.uc.Execute(t.Context(), playerPhotoFixture("A")); err != nil {
		t.Fatal(err)
	}

	if len(c.files.downloads) != 0 || !slices.Equal(c.observer.results, []string{PlayerPhotoSkipped}) {
		t.Fatalf("downloads = %v, results = %v, want a skip", c.files.downloads, c.observer.results)
	}
}

func TestFetchPlayerPhoto_DownloadsAgainWhenFIFAReplacedThePicture(t *testing.T) {
	t.Parallel()

	c := newPlayerPhotoCase(true, "A")

	if err := c.uc.Execute(t.Context(), playerPhotoFixture("B")); err != nil {
		t.Fatal(err)
	}

	if len(c.files.downloads) != 1 || c.marker.guids[7] != "B" {
		t.Fatalf("downloads = %v, marker = %q, want a download and GUID B", c.files.downloads, c.marker.guids[7])
	}
}

func TestFetchPlayerPhoto_DownloadsAgainWhenTheMarkerOrTheFileIsGone(t *testing.T) {
	t.Parallel()

	for name, c := range map[string]playerPhotoCase{
		"marker lost": newPlayerPhotoCase(true, ""),
		"file gone":   newPlayerPhotoCase(false, "A"),
	} {
		if err := c.uc.Execute(t.Context(), playerPhotoFixture("A")); err != nil {
			t.Fatalf("%s: %v", name, err)
		}

		if len(c.files.downloads) != 1 || c.marker.guids[7] != "A" {
			t.Errorf("%s: downloads = %v, marker = %q", name, c.files.downloads, c.marker.guids[7])
		}
	}
}

func TestFetchPlayerPhoto_AFailedDownloadRecordsNothingAndIsReported(t *testing.T) {
	t.Parallel()

	c := newPlayerPhotoCase(false, "")
	c.files.err = errors.New("connection reset")

	if err := c.uc.Execute(t.Context(), playerPhotoFixture("A")); err == nil {
		t.Fatal("want the download error")
	}

	if _, ok := c.marker.guids[7]; ok || !slices.Equal(c.observer.results, []string{PlayerPhotoFailed}) {
		t.Fatalf("marker = %v, results = %v", c.marker.guids, c.observer.results)
	}
}

func TestFetchPlayerPhoto_ARateLimitedSourceIsAnErrorTheRetryRecognises(t *testing.T) {
	t.Parallel()

	c := newPlayerPhotoCase(false, "")
	c.files.err = football.ErrRateLimited

	if err := c.uc.Execute(t.Context(), playerPhotoFixture("A")); !errors.Is(err, football.ErrRateLimited) {
		t.Fatalf("err = %v, want ErrRateLimited", err)
	}
}

func TestFetchPlayerPhoto_RejectsAURLThatIsNotHTTPSOnTheFIFAPhotoHost(t *testing.T) {
	t.Parallel()

	for _, url := range []string{
		"http://digitalhub.fifa.com/a",
		"https://evil.example.com/a",
		"https://digitalhub.fifa.com.evil.example.com/a",
		"https://user@digitalhub.fifa.com/a",
		"https://localhost:6379/a",
		"file:///etc/passwd",
		"",
	} {
		c := newPlayerPhotoCase(false, "")
		photo := playerPhotoFixture("A")
		photo.PictureURL = url

		if err := c.uc.Execute(t.Context(), photo); !errors.Is(err, football.ErrInvalidInput) {
			t.Errorf("%q: err = %v, want ErrInvalidInput", url, err)
		}

		if len(c.files.downloads) != 0 || !slices.Equal(c.observer.results, []string{PlayerPhotoFailed}) {
			t.Errorf("%q: downloads = %v, results = %v, want nothing requested", url, c.files.downloads, c.observer.results)
		}
	}
}

func TestFetchPlayerPhoto_RejectsAnEventWithoutAPlayerOrAGUID(t *testing.T) {
	t.Parallel()

	c := newPlayerPhotoCase(false, "")

	for _, photo := range []football.PlayerPhoto{
		{PictureGUID: "A", PictureURL: "https://digitalhub.fifa.com/a"},
		playerPhotoFixture(""),
	} {
		if err := c.uc.Execute(t.Context(), photo); !errors.Is(err, football.ErrInvalidInput) {
			t.Errorf("%+v: err = %v, want ErrInvalidInput", photo, err)
		}
	}
}

func TestFetchPlayerPhoto_ACancelledContextDoesNotWaitForADownloadSlot(t *testing.T) {
	t.Parallel()

	c := newPlayerPhotoCase(false, "")
	uc := c.uc.WithConcurrency(1)
	uc.slots <- struct{}{}

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	if err := uc.Execute(ctx, playerPhotoFixture("A")); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
}

func playerPhotoFixture(guid string) football.PlayerPhoto {
	return football.PlayerPhoto{
		PlayerID:    7,
		PictureGUID: guid,
		PictureURL:  "https://digitalhub.fifa.com/transform/abc/7",
	}
}
