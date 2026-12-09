package fifa

import "fifa-dataset/pkg/football"

type (
	// TopSaverResponse is a goalkeeper entry in FIFA's season top savers payload.
	TopSaverResponse struct {
		PlayerInfo          PlayerInfoResponse `json:"PlayerInfo"`
		Rank                uint               `json:"Rank"`
		MatchesPlayed       uint               `json:"MatchesPlayed"`
		ActualMinutesPlayed uint               `json:"ActualMinutesPlayed"`
		Saves               uint               `json:"Saves"`
		SavesRate           float64            `json:"SavesRate"`
	}
)

// ToDomain maps the response entry to its domain entity.
func (tr TopSaverResponse) ToDomain(seasonID uint) football.TopSaver {
	return football.TopSaver{
		SeasonID:      seasonID,
		PlayerID:      stringToUint(tr.PlayerInfo.IDPlayer),
		TeamID:        stringToUint(tr.PlayerInfo.IDTeam),
		Rank:          tr.Rank,
		MatchesPlayed: tr.MatchesPlayed,
		MinutesPlayed: tr.ActualMinutesPlayed,
		Saves:         tr.Saves,
		SavesRate:     tr.SavesRate,
	}
}
