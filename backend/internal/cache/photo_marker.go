package cache

import (
	"context"
	"strconv"
)

const (
	keyPrefixPlayerPhoto = "player_photo:"
)

type (
	// PhotoMarker remembers, per player, the picture GUID whose photo was
	// downloaded. The disk says whether a photo exists, the marker says which
	// version of the picture it is, so the download consumer skips a stored photo
	// whose GUID is unchanged and fetches again when FIFA replaces it.
	//
	// Unlike the ingestion entries it has no expiry: forgetting a marker only
	// costs one repeated download. It is fail-open like the rest of the package,
	// so a Redis error reads as "not downloaded" and is never returned.
	PhotoMarker struct {
		store Store
	}
)

// NewPhotoMarker returns a PhotoMarker that keeps its entries in store.
func NewPhotoMarker(store Store) *PhotoMarker {
	return &PhotoMarker{store: store}
}

// DownloadedGUID returns the GUID last downloaded for the player, and whether
// there is one.
func (m PhotoMarker) DownloadedGUID(ctx context.Context, playerID uint) (string, bool) {
	value, found, err := m.store.Get(ctx, photoKey(playerID))
	if err != nil || !found {
		return "", false
	}

	return string(value), true
}

// MarkDownloaded records guid as the picture downloaded for the player.
func (m PhotoMarker) MarkDownloaded(ctx context.Context, playerID uint, guid string) {
	_ = m.store.Set(ctx, photoKey(playerID), []byte(guid), 0)
}

func photoKey(playerID uint) string {
	return keyPrefixPlayerPhoto + strconv.FormatUint(uint64(playerID), 10)
}
