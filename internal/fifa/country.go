package fifa

import "fifa-dataset/pkg/football"

type (
	// CountryResponse is FIFA's country payload.
	CountryResponse struct {
		IDCountry     string          `json:"IdCountry"`
		Name          string          `json:"Name"`
		Alias         LocalizedString `json:"Alias"`
		Iso3166Alpha2 string          `json:"Iso3166Alpha2"`
		Iso3166Alpha3 string          `json:"Iso3166Alpha3"`
	}

	// CountriesResponse is a list of CountryResponse.
	CountriesResponse []CountryResponse
)

// ToDomain maps the response to its domain entity.
func (cr CountryResponse) ToDomain() football.Country {
	return football.Country{
		CountryCode: cr.IDCountry,
		Name:        cr.Name,
		Alias:       cr.Alias.Value(),
		ISO2Code:    cr.Iso3166Alpha2,
		ISO3Code:    cr.Iso3166Alpha3,
	}
}

// ToDomain maps the response to its domain entity.
func (cr CountriesResponse) ToDomain() []football.Country {
	countries := make([]football.Country, len(cr))
	for i, r := range cr {
		countries[i] = r.ToDomain()
	}

	return countries
}
