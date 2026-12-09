package fifa

import "fifa-dataset/pkg/football"

type (
	// TopCardsResponse is FIFA's season top cards payload.
	TopCardsResponse struct {
		IDSeason        string `json:"IdSeason"`
		PlayerStatsList []struct {
			PlayerInfo          PlayerInfoResponse `json:"PlayerInfo"`
			Rank                uint               `json:"Rank"`
			MatchesPlayed       uint               `json:"MatchesPlayed"`
			ActualMinutesPlayed uint               `json:"ActualMinutesPlayed"`
			YellowCards         uint               `json:"YellowCards"`
			DoubleYellowCards   uint               `json:"DoubleYellowCards"`
			RedCards            uint               `json:"RedCards"`
			FoulsCommitted      uint               `json:"FoulsCommitted"`
			FoulsSuffered       uint               `json:"FoulsSuffered"`
		} `json:"PlayerStatsList"`
	}
)

// ToDomain maps the response to its domain entities, one per player.
func (tr TopCardsResponse) ToDomain() []football.TopCard {
	seasonID := stringToUint(tr.IDSeason)

	cards := make([]football.TopCard, len(tr.PlayerStatsList))
	for i, p := range tr.PlayerStatsList {
		cards[i] = football.TopCard{
			SeasonID:          seasonID,
			PlayerID:          stringToUint(p.PlayerInfo.IDPlayer),
			TeamID:            stringToUint(p.PlayerInfo.IDTeam),
			Rank:              p.Rank,
			MatchesPlayed:     p.MatchesPlayed,
			MinutesPlayed:     p.ActualMinutesPlayed,
			YellowCards:       p.YellowCards,
			DoubleYellowCards: p.DoubleYellowCards,
			RedCards:          p.RedCards,
			FoulsCommitted:    p.FoulsCommitted,
			FoulsSuffered:     p.FoulsSuffered,
		}
	}

	return cards
}
