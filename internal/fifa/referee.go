package fifa

import (
	"fifa-dataset/pkg/football"
	"time"
)

type (
	RefereeResponse struct {
		IdReferee     string          `json:"IdReferee"`
		IdAssociation string          `json:"IdAssociation"`
		Name          LocalizedString `json:"Name"`
		Alias         LocalizedString `json:"Alias"`
		Country       string          `json:"Country"`
		BirthDate     time.Time       `json:"BirthDate"`
		Role          uint            `json:"Role"`
		Height        uint            `json:"Height"`
		Weight        uint            `json:"Weight"`
	}

	RefereesResponse []RefereeResponse
)

func (rr RefereeResponse) ToDomain() football.Referee {
	return football.Referee{
		RefereeID:       stringToUint(rr.IdReferee),
		AssociationCode: rr.IdAssociation,
		Name:            rr.Name.Value(),
		Alias:           rr.Alias.Value(),
		CountryCode:     rr.Country,
		BirthDate:       rr.BirthDate,
		Role:            football.RefereeRole(rr.Role),
		Height:          rr.Height,
		Weight:          rr.Weight,
	}
}

func (rr RefereesResponse) ToDomain() []football.Referee {
	referees := make([]football.Referee, len(rr))
	for i, r := range rr {
		referees[i] = r.ToDomain()
	}

	return referees
}
