package usecase

import (
	"context"
	"errors"
	"slices"
	"testing"

	"almanaque/pkg/football"
)

type (
	fakePlayerPhotoClient struct {
		photos []football.PlayerPhoto
		err    error
	}

	fakePlayerPhotoRepository struct {
		changed []uint
		saved   []football.PlayerPhoto
		err     error
	}

	fakePlayerPhotoPublisher struct {
		published []uint
		failOn    uint
	}
)

func (f *fakePlayerPhotoClient) GetPlayerPhotos(_ context.Context, _ uint) ([]football.PlayerPhoto, error) {
	return f.photos, f.err
}

func (f *fakePlayerPhotoRepository) SavePlayerPhotos(_ context.Context, photos []football.PlayerPhoto) ([]uint, error) {
	f.saved = photos

	return f.changed, f.err
}

func (f *fakePlayerPhotoPublisher) PublishPlayerPhotoSaved(_ context.Context, photo football.PlayerPhoto) error {
	if photo.PlayerID == f.failOn {
		return errors.New("broker down")
	}

	f.published = append(f.published, photo.PlayerID)

	return nil
}

func TestFetchPlayerPhotos_Execute(t *testing.T) {
	t.Parallel()

	season := football.Season{SeasonID: 255711}
	photos := []football.PlayerPhoto{
		{PlayerID: 1, PictureGUID: "A", PictureURL: "u1"},
		{PlayerID: 2, PictureGUID: "B", PictureURL: "u2"},
		{PlayerID: 3, PictureGUID: "C", PictureURL: "u3"},
	}

	t.Run("publishes only the pictures the repository reports as new or changed", func(t *testing.T) {
		t.Parallel()

		r := &fakePlayerPhotoRepository{changed: []uint{3, 1}}
		p := &fakePlayerPhotoPublisher{}

		if err := NewFetchPlayerPhotos(&fakePlayerPhotoClient{photos: photos}, r, p).Execute(t.Context(), season); err != nil {
			t.Fatal(err)
		}

		if len(r.saved) != 3 {
			t.Fatalf("saved %d pictures, want all 3", len(r.saved))
		}

		// in the order FIFA listed them, whatever order the repository answered
		if !slices.Equal(p.published, []uint{1, 3}) {
			t.Fatalf("published %v, want [1 3]", p.published)
		}
	})

	t.Run("publishes nothing when every picture is already stored", func(t *testing.T) {
		t.Parallel()

		p := &fakePlayerPhotoPublisher{}

		if err := NewFetchPlayerPhotos(&fakePlayerPhotoClient{photos: photos}, &fakePlayerPhotoRepository{}, p).Execute(t.Context(), season); err != nil {
			t.Fatal(err)
		}

		if len(p.published) != 0 {
			t.Fatalf("published %v, want 0", p.published)
		}
	})

	t.Run("an edition without pictures stores and publishes nothing", func(t *testing.T) {
		t.Parallel()

		p := &fakePlayerPhotoPublisher{}

		if err := NewFetchPlayerPhotos(&fakePlayerPhotoClient{}, &fakePlayerPhotoRepository{}, p).Execute(t.Context(), season); err != nil {
			t.Fatal(err)
		}

		if len(p.published) != 0 {
			t.Fatalf("published %v, want 0", p.published)
		}
	})

	t.Run("a client error stops before storing", func(t *testing.T) {
		t.Parallel()

		wantErr := errors.New("fifa down")
		r := &fakePlayerPhotoRepository{}

		err := NewFetchPlayerPhotos(&fakePlayerPhotoClient{err: wantErr}, r, &fakePlayerPhotoPublisher{}).Execute(t.Context(), season)
		if !errors.Is(err, wantErr) || r.saved != nil {
			t.Fatalf("err = %v, saved = %v, want the client error and nothing saved", err, r.saved)
		}
	})

	t.Run("a repository error publishes nothing", func(t *testing.T) {
		t.Parallel()

		wantErr := errors.New("db down")
		p := &fakePlayerPhotoPublisher{}

		err := NewFetchPlayerPhotos(&fakePlayerPhotoClient{photos: photos}, &fakePlayerPhotoRepository{err: wantErr, changed: []uint{1}}, p).Execute(t.Context(), season)
		if !errors.Is(err, wantErr) || len(p.published) != 0 {
			t.Fatalf("err = %v, published = %v", err, p.published)
		}
	})

	t.Run("a publish error is returned", func(t *testing.T) {
		t.Parallel()

		p := &fakePlayerPhotoPublisher{failOn: 2}

		err := NewFetchPlayerPhotos(&fakePlayerPhotoClient{photos: photos}, &fakePlayerPhotoRepository{changed: []uint{1, 2, 3}}, p).Execute(t.Context(), season)
		if err == nil {
			t.Fatal("want the publish error")
		}

		if len(p.published) != 1 {
			t.Fatalf("published %v, want 1", p.published)
		}
	})
}
