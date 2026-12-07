package football

type (
	// Country is a country as FIFA knows it, which is not quite the ISO list:
	// FIFA carries its own code alongside the ISO 3166 ones.
	Country struct {
		// CountryCode is FIFA's own code, e.g. "BRA". This is the value
		// GetCountry takes and the one other entities reference.
		CountryCode string `json:"country_code"`
		// Name is the country's English name, e.g. "Brazil". Unlike Alias, it
		// is not localized.
		Name string `json:"name"`
		// Alias is FIFA's localized display name for the country.
		Alias string `json:"alias"`
		// ISO2Code is the ISO 3166 alpha-2 code, e.g. "BR".
		ISO2Code string `json:"iso_2_code"`
		// ISO3Code is the ISO 3166 alpha-3 code, e.g. "BRA".
		ISO3Code string `json:"iso_3_code"`
	}
)
