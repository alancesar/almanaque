package fifa

import "fifa-dataset/pkg/football"

type (
	CityResponse struct {
		IdCity  string `json:"IdCity"`
		Name    string `json:"Name"`
		Country string `json:"Country"`
	}
)

func (cr CityResponse) ToDomain() football.City {
	return football.City{
		CityID:      stringToUint(cr.IdCity),
		Name:        cr.Name,
		CountryCode: cr.Country,
	}
}
