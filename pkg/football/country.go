package football

type (
	Country struct {
		CountryCode string `json:"country_code"`
		Name        string `json:"name"`
		Alias       string `json:"alias"`
		ISO2        string `json:"iso_2"`
		ISO3        string `json:"iso_3"`
	}
)
