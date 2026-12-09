package fifa

import "fifa-dataset/pkg/football"

type (
	// SquadResponse is FIFA's squad payload.
	SquadResponse struct {
		IDCompetition string                `json:"IdCompetition"`
		IDSeason      string                `json:"IdSeason"`
		IDTeam        string                `json:"IdTeam"`
		TeamName      LocalizedString       `json:"TeamName"`
		Players       []PlayerSquadResponse `json:"Players"`
	}
)

// ToDomain maps the response to its domain entity.
func (sr SquadResponse) ToDomain() football.Squad {
	seasonID := stringToUint(sr.IDSeason)

	players := make([]football.SquadPlayer, len(sr.Players))
	for i, player := range sr.Players {
		players[i] = player.ToDomain(seasonID)
	}

	return football.Squad{
		CompetitionID: stringToUint(sr.IDCompetition),
		SeasonID:      seasonID,
		TeamID:        stringToUint(sr.IDTeam),
		Players:       players,
	}
}
