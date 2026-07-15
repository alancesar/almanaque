package fifa

import (
	"fifa-dataset/pkg/competition"
	"time"
)

type (
	SeasonResponse struct {
		Abbreviation string    `json:"Abbreviation"`
		EndDate      time.Time `json:"EndDate"`
		HostTeams    []struct {
			IdTeam string `json:"IdTeam"`
		} `json:"HostTeams"`
		IdCompetition       string          `json:"IdCompetition"`
		IdConfederation     []string        `json:"IdConfederation"`
		IdMemberAssociation []string        `json:"IdMemberAssociation"`
		IdSeason            string          `json:"IdSeason"`
		Name                LocalizedString `json:"Name"`
		StartDate           time.Time       `json:"StartDate"`
	}
)

func (sr SeasonResponse) ToDomain() competition.Season {
	hostTeams := make([]uint, len(sr.HostTeams))
	for i, team := range sr.HostTeams {
		hostTeams[i] = stringToUint(team.IdTeam)
	}

	return competition.Season{
		SeasonID:      stringToUint(sr.IdSeason),
		CompetitionID: stringToUint(sr.IdCompetition),
		Name:          sr.Name.Value(),
		Abbreviation:  sr.Abbreviation,
		HostTeams:     hostTeams,
		Members:       sr.IdMemberAssociation,
	}
}
