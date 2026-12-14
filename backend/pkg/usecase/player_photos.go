package usecase

import (
	"context"

	"almanaque/pkg/football"
)

type (
	// PlayerPhotoClient fetches the pictures FIFA lists for a season's players.
	PlayerPhotoClient interface {
		GetPlayerPhotos(ctx context.Context, seasonID uint) ([]football.PlayerPhoto, error)
	}

	// PlayerPhotoRepository stores the pictures and reports which ones are new.
	PlayerPhotoRepository interface {
		SavePlayerPhotos(ctx context.Context, photos []football.PlayerPhoto) ([]uint, error)
	}

	// PlayerPhotoEventPublisher announces a player's picture, once per player.
	PlayerPhotoEventPublisher interface {
		PublishPlayerPhotoSaved(ctx context.Context, photo football.PlayerPhoto) error
	}

	// FetchPlayerPhotos stores the picture URL and GUID of a season's players and
	// publishes one event for each picture that is new or replaced.
	FetchPlayerPhotos struct {
		c PlayerPhotoClient
		r PlayerPhotoRepository
		p PlayerPhotoEventPublisher
	}
)

// NewFetchPlayerPhotos wires a FetchPlayerPhotos from its client, repository
// and publisher.
func NewFetchPlayerPhotos(c PlayerPhotoClient, r PlayerPhotoRepository, p PlayerPhotoEventPublisher) *FetchPlayerPhotos {
	return &FetchPlayerPhotos{
		c: c,
		r: r,
		p: p,
	}
}

// Execute stores the pictures of the season's players, which the squads step
// has already saved, and publishes PLAYER_PHOTO_SAVED for the ones whose GUID is
// new or changed. An edition without pictures (all but the 2022 and 2026 World
// Cups) stores and publishes nothing, and running a season again publishes
// nothing for a picture already stored.
//
// Known limit: the pictures are stored before the events are published. If a
// publish fails, the retry finds those pictures already stored, reports them as
// unchanged and does not announce them, so they are downloaded only when FIFA
// changes the GUID. Publishing for every picture instead would close this, at
// the cost of one message per player on each run (the download consumer skips
// what it already has).
func (uc FetchPlayerPhotos) Execute(ctx context.Context, season football.Season) error {
	photos, err := uc.c.GetPlayerPhotos(ctx, season.SeasonID)
	if err != nil {
		return err
	}

	changed, err := uc.r.SavePlayerPhotos(ctx, photos)
	if err != nil {
		return err
	}

	if len(changed) == 0 {
		return nil
	}

	isChanged := make(map[uint]struct{}, len(changed))
	for _, id := range changed {
		isChanged[id] = struct{}{}
	}

	for _, photo := range photos {
		if _, ok := isChanged[photo.PlayerID]; !ok {
			continue
		}

		if err := uc.p.PublishPlayerPhotoSaved(ctx, photo); err != nil {
			return err
		}
	}

	return nil
}
