package fifa

import (
	"time"

	"fifa-dataset/pkg/football"
)

type (
	// RefereeResponse is FIFA's referee payload.
	RefereeResponse struct {
		IDReferee     string          `json:"IdReferee"`
		IDAssociation string          `json:"IdAssociation"`
		Name          LocalizedString `json:"Name"`
		Country       string          `json:"Country"`
		BirthDate     time.Time       `json:"BirthDate"`
		Role          uint            `json:"Role"`
		Height        uint            `json:"Height"`
		Weight        uint            `json:"Weight"`
	}

	// RefereesResponse is a list of RefereeResponse.
	RefereesResponse []RefereeResponse
)

// ToDomain maps the response to its domain entity.
func (rr RefereeResponse) ToDomain() football.Referee {
	return football.Referee{
		RefereeID:       stringToUint(rr.IDReferee),
		AssociationCode: rr.IDAssociation,
		Name:            rr.Name.Value(),
		CountryCode:     rr.Country,
		BirthDate:       rr.BirthDate,
		Role:            football.RefereeRole(rr.Role),
		Height:          rr.Height,
		Weight:          rr.Weight,
	}
}

// ToDomain maps the response to its domain entity.
func (rr RefereesResponse) ToDomain() []football.Referee {
	referees := make([]football.Referee, len(rr))
	for i, r := range rr {
		referees[i] = r.ToDomain()
	}

	return referees
}
