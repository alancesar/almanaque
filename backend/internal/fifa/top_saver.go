package fifa

import "fifa-dataset/pkg/football"

type (
	// TopSaversResponse is FIFA's season top savers payload.
	TopSaversResponse struct {
		IDSeason        string `json:"IdSeason"`
		PlayerStatsList []struct {
			PlayerInfo struct {
				IDPlayer string `json:"IdPlayer"`
				IDTeam   string `json:"IdTeam"`
			} `json:"PlayerInfo"`
			Rank                uint    `json:"Rank"`
			MatchesPlayed       uint    `json:"MatchesPlayed"`
			ActualMinutesPlayed uint    `json:"ActualMinutesPlayed"`
			Saves               uint    `json:"Saves"`
			SavesRate           float64 `json:"SavesRate"`
		} `json:"PlayerStatsList"`
	}
)

// ToDomain maps the response to its domain entities, one per goalkeeper.
func (tr TopSaversResponse) ToDomain() []football.TopSaver {
	seasonID := stringToUint(tr.IDSeason)

	savers := make([]football.TopSaver, len(tr.PlayerStatsList))
	for i, p := range tr.PlayerStatsList {
		savers[i] = football.TopSaver{
			SeasonID:      seasonID,
			PlayerID:      stringToUint(p.PlayerInfo.IDPlayer),
			TeamID:        stringToUint(p.PlayerInfo.IDTeam),
			Rank:          p.Rank,
			MatchesPlayed: p.MatchesPlayed,
			MinutesPlayed: p.ActualMinutesPlayed,
			Saves:         p.Saves,
			SavesRate:     p.SavesRate,
		}
	}

	return savers
}
