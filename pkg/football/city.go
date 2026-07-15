package football

type (
	Location struct {
		Latitude  float32 `json:"latitude"`
		Longitude float32 `json:"longitude"`
		Altitude  float32 `json:"altitude"`
	}

	City struct {
		CityID      uint      `json:"city_id"`
		Name        string    `json:"name"`
		Alias       string    `json:"alias"`
		CountryCode string    `json:"country_code"`
		State       string    `json:"state"`
		TimeZoneID  string    `json:"time_zone_id"`
		Location    *Location `json:"location"`
	}
)
