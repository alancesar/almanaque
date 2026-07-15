package fifa

import "fifa-dataset/pkg/competition"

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

func (tr TeamResponse) ToDomain() competition.Team {
	return competition.Team{
		TeamID:          stringToUint(tr.IdTeam),
		CountryCode:     tr.IdCountry,
		AssociationID:   tr.IdAssociation,
		ConfederationID: tr.IdConfederation,
		Name:            tr.Name.Value(),
		DisplayName:     tr.DisplayName.Value(),
		ShortName:       tr.ShortClubName,
		Gender:          competition.Gender(tr.Gender),
		Type:            competition.TeamType(tr.Type),
	}
}
