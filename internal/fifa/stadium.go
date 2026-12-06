package fifa

import (
	"fifa-dataset/pkg/football"
)

type (
	// StadiumResponse is FIFA's stadium payload.
	StadiumResponse struct {
		IDStadium string          `json:"IdStadium"`
		Name      LocalizedString `json:"Name"`
		IDCity    string          `json:"IdCity"`
	}

	// StadiumsResponse is a list of StadiumResponse.
	StadiumsResponse []StadiumResponse
)

// ToDomain maps the response to its domain entity.
func (sr StadiumResponse) ToDomain() football.Stadium {
	return football.Stadium{
		StadiumID: stringToUint(sr.IDStadium),
		Name:      sr.Name.Value(),
		CityID:    stringToUint(sr.IDCity),
	}
}

// ToDomain maps the response to its domain entity.
func (sr StadiumsResponse) ToDomain() []football.Stadium {
	stadiums := make([]football.Stadium, len(sr))
	for i, s := range sr {
		stadiums[i] = s.ToDomain()
	}

	return stadiums
}
