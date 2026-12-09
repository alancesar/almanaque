package fifa

import "fifa-dataset/pkg/football"

type (
	// TopScorerResponse is a player entry in FIFA's season top scorers payload.
	TopScorerResponse struct {
		PlayerStatResponse
		GoalsScored          uint `json:"GoalsScored"`
		Assists              uint `json:"Assists"`
		GoalsScoredOnPenalty uint `json:"GoalsScoredOnPenalty"`
		TotalAttempts        uint `json:"TotalAttempts"`
		AttemptsOnTarget     uint `json:"AttemptsOnTarget"`
	}
)

// ToDomain maps the response entry to its domain entity.
func (tr TopScorerResponse) ToDomain(seasonID uint) football.TopScorer {
	return football.TopScorer{
		PlayerRanking:    tr.toRanking(seasonID),
		Goals:            tr.GoalsScored,
		Assists:          tr.Assists,
		PenaltyGoals:     tr.GoalsScoredOnPenalty,
		Attempts:         tr.TotalAttempts,
		AttemptsOnTarget: tr.AttemptsOnTarget,
	}
}
