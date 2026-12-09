package entity

import "fifa-dataset/pkg/football"

type (
	// HeadToHeadTopScorer is the aggregated goal count row for a player across
	// a set of head-to-head matches. It is a query result, not a table of its own.
	HeadToHeadTopScorer struct {
		PlayerID uint `db:"player_id"`
		TeamID   uint `db:"team_id"`
		Goals    uint `db:"goals"`
	}
)

// ToDomain pairs the row's goal tally with its resolved player record.
func (s HeadToHeadTopScorer) ToDomain(player football.Player) football.HeadToHeadTopScorer {
	return football.HeadToHeadTopScorer{
		Player: player,
		TeamID: s.TeamID,
		Goals:  s.Goals,
	}
}
