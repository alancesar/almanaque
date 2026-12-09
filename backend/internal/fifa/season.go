package fifa

import (
	"time"

	"fifa-dataset/pkg/football"
)

type (
	// SeasonResponse is FIFA's season payload.
	SeasonResponse struct {
		Abbreviation        string            `json:"Abbreviation"`
		EndDate             time.Time         `json:"EndDate"`
		HostTeams           []TeamRefResponse `json:"HostTeams"`
		IDCompetition       string            `json:"IdCompetition"`
		IDConfederation     []string          `json:"IdConfederation"`
		IDMemberAssociation []string          `json:"IdMemberAssociation"`
		IDSeason            string            `json:"IdSeason"`
		Name                LocalizedString   `json:"Name"`
		StartDate           time.Time         `json:"StartDate"`
	}
)

// ToDomain maps the response to its domain entity.
func (sr SeasonResponse) ToDomain() football.Season {
	hostTeams := make([]uint, len(sr.HostTeams))
	for i, team := range sr.HostTeams {
		hostTeams[i] = stringToUint(team.IDTeam)
	}

	return football.Season{
		SeasonID:      stringToUint(sr.IDSeason),
		CompetitionID: stringToUint(sr.IDCompetition),
		Name:          sr.Name.Value(),
		Abbreviation:  sr.Abbreviation,
		StartDate:     sr.StartDate,
		EndDate:       sr.EndDate,
		HostTeams:     hostTeams,
		Members:       sr.IDMemberAssociation,
	}
}
