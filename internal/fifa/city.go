package fifa

import "fifa-dataset/pkg/football"

type (
	LocationResponse struct {
		Latitude  float32 `json:"Latitude"`
		Longitude float32 `json:"Longitude"`
		Altitude  float32 `json:"Altitude"`
	}

	CityResponse struct {
		IdCity     string            `json:"IdCity"`
		Name       string            `json:"Name"`
		Alias      LocalizedString   `json:"Alias"`
		Country    string            `json:"Country"`
		State      string            `json:"State"`
		TimeZoneId string            `json:"TimeZoneId"`
		Location   *LocationResponse `json:"Location"`
	}
)

func (lr LocationResponse) ToDomain() football.Location {
	return football.Location{
		Latitude:  lr.Latitude,
		Longitude: lr.Longitude,
		Altitude:  lr.Altitude,
	}
}

func (cr CityResponse) ToDomain() football.City {
	var location *football.Location
	if cr.Location != nil {
		l := cr.Location.ToDomain()
		location = &l
	}

	return football.City{
		CityID:      stringToUint(cr.IdCity),
		Name:        cr.Name,
		Alias:       cr.Alias.Value(),
		CountryCode: cr.Country,
		State:       cr.State,
		TimeZoneID:  cr.TimeZoneId,
		Location:    location,
	}
}
