package fifa

import "fifa-dataset/pkg/football"

type (
	// TopAttemptResponse is a player entry in FIFA's season top attempts payload.
	TopAttemptResponse struct {
		PlayerInfo              PlayerInfoResponse `json:"PlayerInfo"`
		Rank                    uint               `json:"Rank"`
		MatchesPlayed           uint               `json:"MatchesPlayed"`
		ActualMinutesPlayed     uint               `json:"ActualMinutesPlayed"`
		TotalAttempts           uint               `json:"TotalAttempts"`
		AttemptsOnTarget        uint               `json:"AttemptsOnTarget"`
		AttemptsOffTarget       uint               `json:"AttemptsOffTarget"`
		AttemptsAgainstWoodwork uint               `json:"AttemptsAgainstWoodwork"`
		AttemptsBlocked         uint               `json:"AttemptsBlocked"`
	}
)

// ToDomain maps the response entry to its domain entity.
func (tr TopAttemptResponse) ToDomain(seasonID uint) football.TopAttempt {
	return football.TopAttempt{
		SeasonID:          seasonID,
		PlayerID:          stringToUint(tr.PlayerInfo.IDPlayer),
		TeamID:            stringToUint(tr.PlayerInfo.IDTeam),
		Rank:              tr.Rank,
		MatchesPlayed:     tr.MatchesPlayed,
		MinutesPlayed:     tr.ActualMinutesPlayed,
		Attempts:          tr.TotalAttempts,
		AttemptsOnTarget:  tr.AttemptsOnTarget,
		AttemptsOffTarget: tr.AttemptsOffTarget,
		AttemptsWoodwork:  tr.AttemptsAgainstWoodwork,
		AttemptsBlocked:   tr.AttemptsBlocked,
	}
}
