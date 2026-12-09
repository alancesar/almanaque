package fifa

import "fifa-dataset/pkg/football"

type (
	// TeamResponse is FIFA's team payload.
	TeamResponse struct {
		Abbreviation    string          `json:"Abbreviation"`
		AgeType         uint            `json:"AgeType"`
		DisplayName     LocalizedString `json:"DisplayName"`
		Gender          uint            `json:"Gender"`
		IDAssociation   string          `json:"IdAssociation"`
		IDConfederation string          `json:"IdConfederation"`
		IDCountry       string          `json:"IdCountry"`
		IDTeam          string          `json:"IdTeam"`
		Name            LocalizedString `json:"Name"`
		ShortClubName   string          `json:"ShortClubName"`
		Type            uint            `json:"Type"`
	}
)

// ToDomain maps the response to its domain entity.
func (tr TeamResponse) ToDomain() football.Team {
	return football.Team{
		TeamID:            stringToUint(tr.IDTeam),
		CountryCode:       tr.IDCountry,
		AssociationCode:   tr.IDAssociation,
		ConfederationCode: tr.IDConfederation,
		Name:              tr.Name.Value(),
		DisplayName:       tr.DisplayName.Value(),
		ShortName:         tr.ShortClubName,
		Gender:            football.Gender(tr.Gender),
		Type:              football.TeamType(tr.Type),
		AgeType:           football.AgeType(tr.AgeType),
	}
}
