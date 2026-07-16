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
	for i, squad := range sr {
		players := make([]football.SquadPlayer, len(squad.Players))
		for j, player := range squad.Players {
			players[j] = player.ToDomain(stringToUint(squad.IdSeason))
		}

		squads[i] = squad.ToDomain(players)
	}

	return squads
}
