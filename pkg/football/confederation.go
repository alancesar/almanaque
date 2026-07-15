package football

type (
	Confederation struct {
		ConfederationCode string `json:"confederation_code"`
		Name              string `json:"name"`
		Acronym           string `json:"acronym"`
		CountryCode       string `json:"country_code"`
	}
)
