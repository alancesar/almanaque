package event

import "almanaque/pkg/football"

// PlayerPhotoSaved is the Type of the event published for a player whose picture
// FIFA has just given a new GUID.
const (
	PlayerPhotoSaved Type = "PLAYER_PHOTO_SAVED"
)

type (
	// PlayerPhoto is the envelope published once a player's picture URL and GUID
	// are stored and differ from what was stored before. The payload is the
	// football.PlayerPhoto, so the consumer needs no lookup to download it.
	PlayerPhoto struct {
		Type    Type                 `json:"type"`
		Payload football.PlayerPhoto `json:"payload"`
	}
)
