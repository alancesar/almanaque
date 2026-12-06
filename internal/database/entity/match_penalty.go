package entity

import "fifa-dataset/pkg/football"

type (
	// MatchPenalty is the database row of the match penalty table.
	MatchPenalty struct {
		MatchDetailsKey
		EventID uint `db:"event_id"`
		// Order is the kick's 0-based position among the match's penalties,
		// the only reliable kick order in a shootout, where minutes repeat.
		Order             uint   `db:"sequence"`
		PlayerID          uint   `db:"player_id"`
		GoalkeeperID      *uint  `db:"goalkeeper_id"`
		Outcome           string `db:"outcome"`
		Minute            string `db:"minute"`
		Period            string `db:"period"`
		ShootoutScoreHome uint   `db:"shootout_score_home"`
		ShootoutScoreAway uint   `db:"shootout_score_away"`
	}
)

// NewMatchPenalty maps the domain match penalty to its database row.
func NewMatchPenalty(mk football.MatchKey, p football.MatchPenalty) MatchPenalty {
	return MatchPenalty{
		MatchDetailsKey:   NewMatchDetailsKey(mk, p.TeamID),
		EventID:           p.EventID,
		Order:             p.Order,
		PlayerID:          p.PlayerID,
		GoalkeeperID:      p.GoalkeeperID,
		Outcome:           p.Outcome.String(),
		Minute:            p.Minute,
		Period:            p.Period.String(),
		ShootoutScoreHome: p.ShootoutScore.Home,
		ShootoutScoreAway: p.ShootoutScore.Away,
	}
}

// ToDomain maps the database row back to its domain entity.
func (mp MatchPenalty) ToDomain() football.MatchPenalty {
	return football.MatchPenalty{
		EventID:      mp.EventID,
		Order:        mp.Order,
		TeamID:       mp.TeamID,
		PlayerID:     mp.PlayerID,
		GoalkeeperID: mp.GoalkeeperID,
		Outcome:      football.ParsePenaltyOutcome(mp.Outcome),
		Minute:       mp.Minute,
		Period:       football.ParseMatchPeriod(mp.Period),
		ShootoutScore: football.Score{
			Home: mp.ShootoutScoreHome,
			Away: mp.ShootoutScoreAway,
		},
	}
}

// TableName returns the name of the table the row is stored in.
func (mp MatchPenalty) TableName() string {
	return "match_penalty"
}
