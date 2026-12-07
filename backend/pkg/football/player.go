package football

import (
	"time"
)

type (
	// Player is a footballer's season-independent details. Squad membership,
	// shirt number and position change from season to season and live on
	// SquadPlayer instead.
	//
	// A Player currently only ever arrives embedded in a Squad: FIFA serves
	// one directly from GET /players/{idPlayer}, but fifa.Client does not wire
	// that endpoint up yet.
	Player struct {
		PlayerID uint `json:"player_id"`
		// Name is the player's full name, with the surname upper-cased the way
		// FIFA writes it: "Matt TURNER".
		Name string `json:"name"`
		// ShortName is FIFA's abbreviated form for listings and scoreboards.
		ShortName string    `json:"short_name"`
		BirthDate time.Time `json:"birth_date"`
		// Weight is in kilograms, 0 when FIFA has no figure.
		Weight float32 `json:"width"`
		// Height is in centimetres, 0 when FIFA has no figure.
		Height float32 `json:"height"`
	}
)
