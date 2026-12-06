package fifa

import "fifa-dataset/pkg/football"

type (
	CityResponse struct {
		IDCity  string `json:"IdCity"`
		Name    string `json:"Name"`
		Country string `json:"Country"`
	}
)

func (cr CityResponse) ToDomain() football.City {
	return football.City{
		CityID:      stringToUint(cr.IDCity),
		Name:        cr.Name,
		CountryCode: cr.Country,
	}
}
