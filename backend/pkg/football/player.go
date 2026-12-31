package football

import (
	"time"
)

type (
	// Player is a footballer's season-independent details. Squad membership,
	// shirt number and position change from season to season and live on
	// SquadPlayer instead.
	//
	// A Player arrives embedded in a Squad, or alone from
	// GET /players/{idPlayer} when the squads omit one who played.
	Player struct {
		PlayerID uint `json:"player_id"`
		// Name is the player's full name, with the surname upper-cased the way
		// FIFA writes it: "Matt TURNER".
		Name string `json:"name"`
		// ShortName is FIFA's abbreviated form for listings and scoreboards.
		ShortName string `json:"short_name"`
		// FullName is the player's name in full, "Edson Arantes do Nascimento" for
		// Pelé. FIFA does not send it: it is empty unless curated.
		FullName  string    `json:"full_name,omitempty"`
		BirthDate time.Time `json:"birth_date"`
		// Weight is in kilograms, 0 when FIFA has no figure.
		Weight float32 `json:"width"`
		// Height is in centimetres, 0 when FIFA has no figure.
		Height float32 `json:"height"`
	}

	// PlayerPhoto is the picture FIFA publishes for a player, as listed in
	// GET /players/seasons/{idSeason}. A player without a picture has no
	// PlayerPhoto: FIFA sends one for the men's 2022 and 2026 and the women's 2023
	// World Cups only.
	PlayerPhoto struct {
		PlayerID uint `json:"player_id"`
		// PictureGUID identifies the picture version, not the player: it changes
		// when FIFA replaces the photo. FIFA writes it as 8-4-4-4-16 hex digits,
		// not a canonical UUID, so treat it as an opaque string.
		PictureGUID string `json:"picture_guid"`
		// PictureURL points to FIFA's digitalhub CDN.
		PictureURL string `json:"picture_url"`
	}

	// PhotoCredit is the attribution a photo from Wikimedia is shown with.
	PhotoCredit struct {
		// Author is empty when unknown.
		Author string `json:"author,omitempty"`
		// SourceURL is the file's page on Wikimedia Commons or Wikipedia.
		SourceURL string `json:"source_url"`
		// License is the licence as Commons names it, "CC BY-SA 4.0".
		License string `json:"license"`
		// LicenseURL is empty for a licence with no text, "Public domain".
		LicenseURL string `json:"license_url,omitempty"`
	}
)
