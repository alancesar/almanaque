package fifa

import "fifa-dataset/pkg/competition"

type (
	SquadResponse struct {
		IdCompetition string                `json:"IdCompetition"`
		IdSeason      string                `json:"IdSeason"`
		IdTeam        string                `json:"IdTeam"`
		TeamName      LocalizedString       `json:"TeamName"`
		Players       []PlayerSquadResponse `json:"Players"`
	}

	SquadsResponse []SquadResponse
)

func (sr SquadResponse) ToDomain(players []competition.PlayerSquad) competition.Squad {
	return competition.Squad{
		CompetitionID: stringToUint(sr.IdCompetition),
		SeasonID:      stringToUint(sr.IdSeason),
		TeamID:        stringToUint(sr.IdTeam),
		Players:       players,
	}
}

func (sr SquadsResponse) ToDomain() []competition.Squad {
	squads := make([]competition.Squad, len(sr))
	for i, result := range sr {
		players := make([]competition.PlayerSquad, len(result.Players))
		for j, player := range result.Players {
			players[j] = player.ToDomain()
		}

		squads[i] = result.ToDomain(players)
	}

	return squads
}
