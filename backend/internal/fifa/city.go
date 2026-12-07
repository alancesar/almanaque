package fifa

import "fifa-dataset/pkg/football"

type (
	// CityResponse is FIFA's city payload.
	CityResponse struct {
		IDCity  string `json:"IdCity"`
		Name    string `json:"Name"`
		Country string `json:"Country"`
	}
)

// ToDomain maps the response to its domain entity.
func (cr CityResponse) ToDomain() football.City {
	return football.City{
		CityID:      stringToUint(cr.IDCity),
		Name:        cr.Name,
		CountryCode: cr.Country,
	}
}
