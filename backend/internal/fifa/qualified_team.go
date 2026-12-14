package fifa

import "almanaque/pkg/football"

type (
	// QualifiedTeamResponse is FIFA's qualified team payload: a team that has
	// a place in a season.
	QualifiedTeamResponse struct {
		IDCompetition string          `json:"IdCompetition"`
		IDSeason      string          `json:"IdSeason"`
		IDTeam        string          `json:"IdTeam"`
		IDCountry     string          `json:"IdCountry"`
		TeamName      LocalizedString `json:"TeamName"`
	}
)

// ToDomain maps the response to its domain entity.
func (qr QualifiedTeamResponse) ToDomain() football.QualifiedTeam {
	return football.QualifiedTeam{
		SeasonID:      stringToUint(qr.IDSeason),
		CompetitionID: stringToUint(qr.IDCompetition),
		TeamID:        stringToUint(qr.IDTeam),
		CountryCode:   qr.IDCountry,
	}
}
