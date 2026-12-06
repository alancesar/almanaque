package fifa

import "fifa-dataset/pkg/football"

type (
	SquadResponse struct {
		IDCompetition string                `json:"IdCompetition"`
		IDSeason      string                `json:"IdSeason"`
		IDTeam        string                `json:"IdTeam"`
		TeamName      LocalizedString       `json:"TeamName"`
		Players       []PlayerSquadResponse `json:"Players"`
	}

	SquadsResponse []SquadResponse
)

func (sr SquadResponse) ToDomain(players []football.SquadPlayer) football.Squad {
	return football.Squad{
		CompetitionID: stringToUint(sr.IDCompetition),
		SeasonID:      stringToUint(sr.IDSeason),
		TeamID:        stringToUint(sr.IDTeam),
		Players:       players,
	}
}

func (sr SquadsResponse) ToDomain() []football.Squad {
	squads := make([]football.Squad, len(sr))
	for i, squad := range sr {
		players := make([]football.SquadPlayer, len(squad.Players))
		for j, player := range squad.Players {
			players[j] = player.ToDomain(stringToUint(squad.IDSeason))
		}

		squads[i] = squad.ToDomain(players)
	}

	return squads
}
