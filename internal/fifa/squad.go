package fifa

import "fifa-dataset/pkg/football"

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

func (sr SquadResponse) ToDomain(players []football.SquadPlayer) football.Squad {
	return football.Squad{
		CompetitionID: stringToUint(sr.IdCompetition),
		SeasonID:      stringToUint(sr.IdSeason),
		TeamID:        stringToUint(sr.IdTeam),
		Players:       players,
	}
}

func (sr SquadsResponse) ToDomain() []football.Squad {
	squads := make([]football.Squad, len(sr))
	for i, result := range sr {
		players := make([]football.SquadPlayer, len(result.Players))
		for j, player := range result.Players {
			players[j] = player.ToDomain()
		}

		squads[i] = result.ToDomain(players)
	}

	return squads
}
