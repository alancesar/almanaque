package football

type (
	// City is where a Stadium sits, reached through Stadium.CityID.
	City struct {
		CityID uint `json:"city_id"`
		// Name is the city's name as FIFA stores it, which is often
		// upper-cased, e.g. "ATLANTA".
		Name string `json:"name"`
		// CountryCode is FIFA's code for the country the city is in,
		// e.g. "USA".
		CountryCode string `json:"country_code"`
	}
)
