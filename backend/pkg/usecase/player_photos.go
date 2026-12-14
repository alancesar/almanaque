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

	// PlayerPhotoRepository stores the pictures.
	PlayerPhotoRepository interface {
		SavePlayerPhotos(ctx context.Context, photos []football.PlayerPhoto) error
	}

	// PlayerPhotoEventPublisher announces a player's picture, once per player.
	PlayerPhotoEventPublisher interface {
		PublishPlayerPhotoSaved(ctx context.Context, photo football.PlayerPhoto) error
	}

	// FetchPlayerPhotos stores the picture URL and GUID of a season's players and
	// publishes one event for each picture it lists.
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
// has already saved, and publishes PLAYER_PHOTO_SAVED for every one of them, new
// or not. The events are at-least-once on purpose: the download consumer skips a
// picture whose file is stored and whose GUID it already downloaded, so a repeat
// costs a message and no request, and a publish that failed on a previous
// attempt is made up for on the retry. An edition without pictures (all but the
// 2022 and 2026 World Cups) stores and publishes nothing.
func (uc FetchPlayerPhotos) Execute(ctx context.Context, season football.Season) error {
	photos, err := uc.c.GetPlayerPhotos(ctx, season.SeasonID)
	if err != nil {
		return err
	}

	if err := uc.r.SavePlayerPhotos(ctx, photos); err != nil {
		return err
	}

	for _, photo := range photos {
		if err := uc.p.PublishPlayerPhotoSaved(ctx, photo); err != nil {
			return err
		}
	}

	return nil
}
