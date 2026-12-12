package entity

import "fifa-dataset/pkg/football"

type (
	// SeasonTopScorer is the database row of the season top scorer table.
	SeasonTopScorer struct {
		SeasonPlayerRanking
		Goals            uint   `db:"goals"`
		Assists          uint   `db:"assists"`
		PenaltyGoals     uint   `db:"penalty_goals"`
		Attempts         uint   `db:"attempts"`
		AttemptsOnTarget uint   `db:"attempts_on_target"`
		Source           string `db:"source"`
	}
)

// NewSeasonTopScorer maps the domain top scorer to its database row.
func NewSeasonTopScorer(t football.TopScorer) SeasonTopScorer {
	return SeasonTopScorer{
		SeasonPlayerRanking: NewSeasonPlayerRanking(t.PlayerRanking),
		Goals:               t.Goals,
		Assists:             t.Assists,
		PenaltyGoals:        t.PenaltyGoals,
		Attempts:            t.Attempts,
		AttemptsOnTarget:    t.AttemptsOnTarget,
		Source:              SourceFIFA,
	}
}

// ToDomain maps the database row back to its domain entity.
func (t SeasonTopScorer) ToDomain() football.TopScorer {
	return football.TopScorer{
		PlayerRanking:    t.SeasonPlayerRanking.ToDomain(),
		Goals:            t.Goals,
		Assists:          t.Assists,
		PenaltyGoals:     t.PenaltyGoals,
		Attempts:         t.Attempts,
		AttemptsOnTarget: t.AttemptsOnTarget,
	}
}
