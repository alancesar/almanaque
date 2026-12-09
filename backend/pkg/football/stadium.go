package football

type (
	// Location is a WGS84 latitude/longitude pair. Callers hold it as a
	// pointer because {0, 0} is a valid coordinate on the globe.
	Location struct {
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
	}

	// Stadium is a venue a match is played at. FIFA supplies StadiumID, Name
	// and CityID; Capacity, OpenedYear, Location and PhotoURL come from
	// secondary sources (openfootball/worldcup and Wikidata).
	Stadium struct {
		StadiumID uint `json:"stadium_id"`
		// Name is the stadium's localized name. FIFA drops sponsor names for
		// its own competitions, so Atlanta's venue is "Atlanta Stadium".
		Name string `json:"name"`
		// CityID resolves through GetCity to the City the stadium sits in.
		CityID     uint      `json:"city_id"`
		Capacity   uint      `json:"capacity,omitempty"`
		OpenedYear uint      `json:"opened_year,omitempty"`
		Location   *Location `json:"location,omitempty"`
		PhotoURL   string    `json:"photo_url,omitempty"`
	}
)
