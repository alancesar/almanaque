package fifa

import (
	"fifa-dataset/pkg/football"
	"time"
)

type (
	StadiumResponse struct {
		IdStadium string          `json:"IdStadium"`
		Name      LocalizedString `json:"Name"`
		Capacity  uint            `json:"Capacity"`
		Built     time.Time       `json:"Built"`
		Roof      bool            `json:"Roof"`
		Turf      *uint           `json:"Turf"`
		IdCity    string          `json:"IdCity"`
		CityName  LocalizedString `json:"CityName"`
		IdCountry string          `json:"IdCountry"`
		Latitude  *float32        `json:"Latitude"`
		Longitude *float32        `json:"Longitude"`
	}

	StadiumsResponse []StadiumResponse
)

func (sr StadiumResponse) ToDomain() football.Stadium {
	var turf *football.Turf
	if sr.Turf != nil {
		t := football.Turf(*sr.Turf)
		turf = &t
	}

	var location *football.Location
	if sr.Latitude != nil && sr.Longitude != nil {
		location = &football.Location{
			Latitude:  *sr.Latitude,
			Longitude: *sr.Longitude,
		}
	}

	return football.Stadium{
		StadiumID:   stringToUint(sr.IdStadium),
		Name:        sr.Name.Value(),
		CityID:      stringToUint(sr.IdCity),
		CityName:    sr.CityName.Value(),
		CountryCode: sr.IdCountry,
		Capacity:    sr.Capacity,
		Roof:        sr.Roof,
		Turf:        turf,
		Built:       sr.Built,
		Location:    location,
	}
}

func (sr StadiumsResponse) ToDomain() []football.Stadium {
	stadiums := make([]football.Stadium, len(sr))
	for i, s := range sr {
		stadiums[i] = s.ToDomain()
	}

	return stadiums
}
