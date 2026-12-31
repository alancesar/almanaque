package football

type (
	// Location is a WGS84 latitude/longitude pair. Callers hold it as a
	// pointer because {0, 0} is a valid coordinate on the globe.
	Location struct {
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
	}

	// Stadium is a venue a match is played at. FIFA supplies StadiumID, Name
	// and CityID; Capacity, OpenedYear, Location and the photo come from
	// secondary sources (openfootball/worldcup and Wikimedia).
	Stadium struct {
		StadiumID uint `json:"stadium_id"`
		// Name is the stadium's localized name. FIFA drops sponsor names for
		// its own competitions, so Atlanta's venue is "Atlanta Stadium".
		Name string `json:"name"`
		// CityID resolves through GetCity to the City the stadium sits in.
		CityID uint `json:"city_id"`
		// CityName, CountryCode and CountryName say where the stadium is,
		// resolved through its city. They stay empty when a read does not
		// join them or the stadium has no city; FIFA often sends city names
		// in upper case ("ATLANTA").
		CityName    string    `json:"city_name,omitempty"`
		CountryCode string    `json:"country_code,omitempty"`
		CountryName string    `json:"country_name,omitempty"`
		Capacity    uint      `json:"capacity,omitempty"`
		OpenedYear  uint      `json:"opened_year,omitempty"`
		Location    *Location `json:"location,omitempty"`
		PhotoURL    string    `json:"photo_url,omitempty"`
		// PhotoCredit is nil when the read does not join it.
		PhotoCredit *PhotoCredit `json:"photo_credit,omitempty"`
	}
)
