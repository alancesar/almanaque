package fifa

import "fifa-dataset/pkg/football"

type (
	ConfederationResponse struct {
		IdConfederation      string          `json:"IdConfederation"`
		Name                 LocalizedString `json:"Name"`
		ConfederationAcronym LocalizedString `json:"ConfederationAcronym"`
		Country              string          `json:"Country"`
		NumberOfAssociations uint            `json:"NumberOfAssociations"`
		OrderPosition        uint            `json:"OrderPosition"`
	}

	ConfederationsResponse []ConfederationResponse
)

func (cr ConfederationResponse) ToDomain() football.Confederation {
	return football.Confederation{
		ConfederationCode:    cr.IdConfederation,
		Name:                 cr.Name.Value(),
		Acronym:              cr.ConfederationAcronym.Value(),
		CountryCode:          cr.Country,
		NumberOfAssociations: cr.NumberOfAssociations,
		Order:                cr.OrderPosition,
	}
}

func (cr ConfederationsResponse) ToDomain() []football.Confederation {
	confederations := make([]football.Confederation, len(cr))
	for i, c := range cr {
		confederations[i] = c.ToDomain()
	}

	return confederations
}
