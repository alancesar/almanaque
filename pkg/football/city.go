package football

type (
	City struct {
		CityID      uint   `json:"city_id"`
		Name        string `json:"name"`
		CountryCode string `json:"country_code"`
	}
)
