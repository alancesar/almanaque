package football

type (
	Country struct {
		CountryCode string `json:"country_code"`
		Name        string `json:"name"`
		Alias       string `json:"alias"`
		ISO2Code    string `json:"iso_2_code"`
		ISO3Code    string `json:"iso_3_code"`
	}
)
