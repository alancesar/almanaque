package entity

import "fifa-dataset/pkg/football"

type (
	// SeasonTopAttempt is the database row of the season top attempt table.
	SeasonTopAttempt struct {
		SeasonPlayerRanking
		Attempts          uint `db:"attempts"`
		AttemptsOnTarget  uint `db:"attempts_on_target"`
		AttemptsOffTarget uint `db:"attempts_off_target"`
		AttemptsWoodwork  uint `db:"attempts_woodwork"`
		AttemptsBlocked   uint `db:"attempts_blocked"`
	}
)

// NewSeasonTopAttempt maps the domain top attempt to its database row.
func NewSeasonTopAttempt(a football.TopAttempt) SeasonTopAttempt {
	return SeasonTopAttempt{
		SeasonPlayerRanking: NewSeasonPlayerRanking(a.PlayerRanking),
		Attempts:            a.Attempts,
		AttemptsOnTarget:    a.AttemptsOnTarget,
		AttemptsOffTarget:   a.AttemptsOffTarget,
		AttemptsWoodwork:    a.AttemptsWoodwork,
		AttemptsBlocked:     a.AttemptsBlocked,
	}
}

// ToDomain maps the database row back to its domain entity.
func (a SeasonTopAttempt) ToDomain() football.TopAttempt {
	return football.TopAttempt{
		PlayerRanking:     a.SeasonPlayerRanking.ToDomain(),
		Attempts:          a.Attempts,
		AttemptsOnTarget:  a.AttemptsOnTarget,
		AttemptsOffTarget: a.AttemptsOffTarget,
		AttemptsWoodwork:  a.AttemptsWoodwork,
		AttemptsBlocked:   a.AttemptsBlocked,
	}
}
