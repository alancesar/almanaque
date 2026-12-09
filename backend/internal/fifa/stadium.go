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
)

// ToDomain maps the response to its domain entity.
func (sr StadiumResponse) ToDomain() football.Stadium {
	return football.Stadium{
		StadiumID: stringToUint(sr.IDStadium),
		Name:      sr.Name.Value(),
		CityID:    stringToUint(sr.IDCity),
	}
}
