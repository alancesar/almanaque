package fifa

import "fifa-dataset/pkg/football"

type (
	// TopScorersResponse is FIFA's season top scorers payload.
	TopScorersResponse struct {
		IDSeason        string `json:"IdSeason"`
		PlayerStatsList []struct {
			PlayerInfo           PlayerInfoResponse `json:"PlayerInfo"`
			Rank                 uint               `json:"Rank"`
			MatchesPlayed        uint               `json:"MatchesPlayed"`
			ActualMinutesPlayed  uint               `json:"ActualMinutesPlayed"`
			GoalsScored          uint               `json:"GoalsScored"`
			Assists              uint               `json:"Assists"`
			GoalsScoredOnPenalty uint               `json:"GoalsScoredOnPenalty"`
			TotalAttempts        uint               `json:"TotalAttempts"`
			AttemptsOnTarget     uint               `json:"AttemptsOnTarget"`
		} `json:"PlayerStatsList"`
	}
)

// ToDomain maps the response to its domain entities, one per player.
func (tr TopScorersResponse) ToDomain() []football.TopScorer {
	seasonID := stringToUint(tr.IDSeason)

	scorers := make([]football.TopScorer, len(tr.PlayerStatsList))
	for i, p := range tr.PlayerStatsList {
		scorers[i] = football.TopScorer{
			SeasonID:         seasonID,
			PlayerID:         stringToUint(p.PlayerInfo.IDPlayer),
			TeamID:           stringToUint(p.PlayerInfo.IDTeam),
			Rank:             p.Rank,
			MatchesPlayed:    p.MatchesPlayed,
			MinutesPlayed:    p.ActualMinutesPlayed,
			Goals:            p.GoalsScored,
			Assists:          p.Assists,
			PenaltyGoals:     p.GoalsScoredOnPenalty,
			Attempts:         p.TotalAttempts,
			AttemptsOnTarget: p.AttemptsOnTarget,
		}
	}

	return scorers
}
