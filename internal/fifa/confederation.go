package fifa

import "fifa-dataset/pkg/football"

type (
	ConfederationResponse struct {
		IDConfederation      string          `json:"IdConfederation"`
		Name                 LocalizedString `json:"Name"`
		ConfederationAcronym LocalizedString `json:"ConfederationAcronym"`
		Country              string          `json:"Country"`
	}

	ConfederationsResponse []ConfederationResponse
)

func (cr ConfederationResponse) ToDomain() football.Confederation {
	return football.Confederation{
		ConfederationCode: cr.IDConfederation,
		Name:              cr.Name.Value(),
		Acronym:           cr.ConfederationAcronym.Value(),
		CountryCode:       cr.Country,
	}
}

func (cr ConfederationsResponse) ToDomain() []football.Confederation {
	confederations := make([]football.Confederation, len(cr))
	for i, c := range cr {
		confederations[i] = c.ToDomain()
	}

	return confederations
}
