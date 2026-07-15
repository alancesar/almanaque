package fifa

import "fifa-dataset/pkg/football"

type (
	TeamResponse struct {
		Abbreviation    string          `json:"Abbreviation"`
		DisplayName     LocalizedString `json:"DisplayName"`
		Gender          uint            `json:"Gender"`
		IdAssociation   string          `json:"IdAssociation"`
		IdConfederation string          `json:"IdConfederation"`
		IdCountry       string          `json:"IdCountry"`
		IdTeam          string          `json:"IdTeam"`
		Name            LocalizedString `json:"Name"`
		ShortClubName   string          `json:"ShortClubName"`
		Type            uint            `json:"Type"`
	}
)

func (tr TeamResponse) ToDomain() football.Team {
	return football.Team{
		TeamID:            stringToUint(tr.IdTeam),
		CountryCode:       tr.IdCountry,
		AssociationCode:   tr.IdAssociation,
		ConfederationCode: tr.IdConfederation,
		Name:              tr.Name.Value(),
		DisplayName:       tr.DisplayName.Value(),
		ShortName:         tr.ShortClubName,
		Gender:            football.Gender(tr.Gender),
		Type:              football.TeamType(tr.Type),
	}
}
