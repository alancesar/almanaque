package fifa

import "fifa-dataset/pkg/football"

type (
	// TopScorerResponse is a player entry in FIFA's season top scorers payload.
	TopScorerResponse struct {
		PlayerInfo           PlayerInfoResponse `json:"PlayerInfo"`
		Rank                 uint               `json:"Rank"`
		MatchesPlayed        uint               `json:"MatchesPlayed"`
		ActualMinutesPlayed  uint               `json:"ActualMinutesPlayed"`
		GoalsScored          uint               `json:"GoalsScored"`
		Assists              uint               `json:"Assists"`
		GoalsScoredOnPenalty uint               `json:"GoalsScoredOnPenalty"`
		TotalAttempts        uint               `json:"TotalAttempts"`
		AttemptsOnTarget     uint               `json:"AttemptsOnTarget"`
	}
)

// ToDomain maps the response entry to its domain entity.
func (tr TopScorerResponse) ToDomain(seasonID uint) football.TopScorer {
	return football.TopScorer{
		SeasonID:         seasonID,
		PlayerID:         stringToUint(tr.PlayerInfo.IDPlayer),
		TeamID:           stringToUint(tr.PlayerInfo.IDTeam),
		Rank:             tr.Rank,
		MatchesPlayed:    tr.MatchesPlayed,
		MinutesPlayed:    tr.ActualMinutesPlayed,
		Goals:            tr.GoalsScored,
		Assists:          tr.Assists,
		PenaltyGoals:     tr.GoalsScoredOnPenalty,
		Attempts:         tr.TotalAttempts,
		AttemptsOnTarget: tr.AttemptsOnTarget,
	}
}
