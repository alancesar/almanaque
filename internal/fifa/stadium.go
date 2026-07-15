package fifa

import (
	"fifa-dataset/pkg/football"
)

type (
	StadiumResponse struct {
		IdStadium string          `json:"IdStadium"`
		Name      LocalizedString `json:"Name"`
		IdCity    string          `json:"IdCity"`
	}

	StadiumsResponse []StadiumResponse
)

func (sr StadiumResponse) ToDomain() football.Stadium {
	return football.Stadium{
		StadiumID: stringToUint(sr.IdStadium),
		Name:      sr.Name.Value(),
		CityID:    stringToUint(sr.IdCity),
	}
}

func (sr StadiumsResponse) ToDomain() []football.Stadium {
	stadiums := make([]football.Stadium, len(sr))
	for i, s := range sr {
		stadiums[i] = s.ToDomain()
	}

	return stadiums
}
