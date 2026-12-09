package entity

import "fifa-dataset/pkg/football"

type (
	// SeasonTopAttempt is the database row of the season top attempt table.
	SeasonTopAttempt struct {
		SeasonID          uint `db:"season_id"`
		PlayerID          uint `db:"player_id"`
		TeamID            uint `db:"team_id"`
		Rank              uint `db:"rank"`
		MatchesPlayed     uint `db:"matches_played"`
		MinutesPlayed     uint `db:"minutes_played"`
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
		SeasonID:          a.SeasonID,
		PlayerID:          a.PlayerID,
		TeamID:            a.TeamID,
		Rank:              a.Rank,
		MatchesPlayed:     a.MatchesPlayed,
		MinutesPlayed:     a.MinutesPlayed,
		Attempts:          a.Attempts,
		AttemptsOnTarget:  a.AttemptsOnTarget,
		AttemptsOffTarget: a.AttemptsOffTarget,
		AttemptsWoodwork:  a.AttemptsWoodwork,
		AttemptsBlocked:   a.AttemptsBlocked,
	}
}

// ToDomain maps the database row back to its domain entity.
func (a SeasonTopAttempt) ToDomain() football.TopAttempt {
	return football.TopAttempt{
		SeasonID:          a.SeasonID,
		PlayerID:          a.PlayerID,
		TeamID:            a.TeamID,
		Rank:              a.Rank,
		MatchesPlayed:     a.MatchesPlayed,
		MinutesPlayed:     a.MinutesPlayed,
		Attempts:          a.Attempts,
		AttemptsOnTarget:  a.AttemptsOnTarget,
		AttemptsOffTarget: a.AttemptsOffTarget,
		AttemptsWoodwork:  a.AttemptsWoodwork,
		AttemptsBlocked:   a.AttemptsBlocked,
	}
}
