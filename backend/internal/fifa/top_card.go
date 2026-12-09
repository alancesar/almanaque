package fifa

import "fifa-dataset/pkg/football"

type (
	// TopCardResponse is a player entry in FIFA's season top cards payload.
	TopCardResponse struct {
		PlayerInfo          PlayerInfoResponse `json:"PlayerInfo"`
		Rank                uint               `json:"Rank"`
		MatchesPlayed       uint               `json:"MatchesPlayed"`
		ActualMinutesPlayed uint               `json:"ActualMinutesPlayed"`
		YellowCards         uint               `json:"YellowCards"`
		DoubleYellowCards   uint               `json:"DoubleYellowCards"`
		RedCards            uint               `json:"RedCards"`
		FoulsCommitted      uint               `json:"FoulsCommitted"`
		FoulsSuffered       uint               `json:"FoulsSuffered"`
	}
)

// ToDomain maps the response entry to its domain entity.
func (tr TopCardResponse) ToDomain(seasonID uint) football.TopCard {
	return football.TopCard{
		SeasonID:          seasonID,
		PlayerID:          stringToUint(tr.PlayerInfo.IDPlayer),
		TeamID:            stringToUint(tr.PlayerInfo.IDTeam),
		Rank:              tr.Rank,
		MatchesPlayed:     tr.MatchesPlayed,
		MinutesPlayed:     tr.ActualMinutesPlayed,
		YellowCards:       tr.YellowCards,
		DoubleYellowCards: tr.DoubleYellowCards,
		RedCards:          tr.RedCards,
		FoulsCommitted:    tr.FoulsCommitted,
		FoulsSuffered:     tr.FoulsSuffered,
	}
}
