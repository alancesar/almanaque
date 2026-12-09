package fifa

import "fifa-dataset/pkg/football"

type (
	// TopAttemptsResponse is FIFA's season top attempts payload.
	TopAttemptsResponse struct {
		IDSeason        string `json:"IdSeason"`
		PlayerStatsList []struct {
			PlayerInfo              PlayerInfoResponse `json:"PlayerInfo"`
			Rank                    uint               `json:"Rank"`
			MatchesPlayed           uint               `json:"MatchesPlayed"`
			ActualMinutesPlayed     uint               `json:"ActualMinutesPlayed"`
			TotalAttempts           uint               `json:"TotalAttempts"`
			AttemptsOnTarget        uint               `json:"AttemptsOnTarget"`
			AttemptsOffTarget       uint               `json:"AttemptsOffTarget"`
			AttemptsAgainstWoodwork uint               `json:"AttemptsAgainstWoodwork"`
			AttemptsBlocked         uint               `json:"AttemptsBlocked"`
		} `json:"PlayerStatsList"`
	}
)

// ToDomain maps the response to its domain entities, one per player.
func (tr TopAttemptsResponse) ToDomain() []football.TopAttempt {
	seasonID := stringToUint(tr.IDSeason)

	attempts := make([]football.TopAttempt, len(tr.PlayerStatsList))
	for i, p := range tr.PlayerStatsList {
		attempts[i] = football.TopAttempt{
			SeasonID:          seasonID,
			PlayerID:          stringToUint(p.PlayerInfo.IDPlayer),
			TeamID:            stringToUint(p.PlayerInfo.IDTeam),
			Rank:              p.Rank,
			MatchesPlayed:     p.MatchesPlayed,
			MinutesPlayed:     p.ActualMinutesPlayed,
			Attempts:          p.TotalAttempts,
			AttemptsOnTarget:  p.AttemptsOnTarget,
			AttemptsOffTarget: p.AttemptsOffTarget,
			AttemptsWoodwork:  p.AttemptsAgainstWoodwork,
			AttemptsBlocked:   p.AttemptsBlocked,
		}
	}

	return attempts
}
