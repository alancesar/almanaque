package fifa

import "fifa-dataset/pkg/football"

type (
	CountryResponse struct {
		IdCountry     string          `json:"IdCountry"`
		Name          string          `json:"Name"`
		Alias         LocalizedString `json:"Alias"`
		Iso3166Alpha2 string          `json:"Iso3166Alpha2"`
		Iso3166Alpha3 string          `json:"Iso3166Alpha3"`
	}
)

func (cr CountryResponse) ToDomain() football.Country {
	return football.Country{
		CountryCode: cr.IdCountry,
		Name:        cr.Name,
		Alias:       cr.Alias.Value(),
		ISO2Code:    cr.Iso3166Alpha2,
		ISO3Code:    cr.Iso3166Alpha3,
	}
}
