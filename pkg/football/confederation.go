package football

type (
	Confederation struct {
		ConfederationID      string `json:"confederation_id"`
		Name                 string `json:"name"`
		Acronym              string `json:"acronym"`
		CountryCode          string `json:"country_code"`
		NumberOfAssociations uint   `json:"number_of_associations"`
		Order                uint   `json:"order"`
	}
)
