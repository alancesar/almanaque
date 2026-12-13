package entity

import "fifa-dataset/pkg/football"

type (
	// MatchPlayerStat is the database row of the match_player_stat table: one
	// metric of one player in one match.
	MatchPlayerStat struct {
		MatchID  uint    `db:"match_id"`
		PlayerID uint    `db:"player_id"`
		Name     string  `db:"name"`
		Value    float64 `db:"value"`
	}
)

// NewMatchPlayerStat maps one metric of a player in a match to its database row.
func NewMatchPlayerStat(matchID, playerID uint, s football.Statistic) MatchPlayerStat {
	return MatchPlayerStat{MatchID: matchID, PlayerID: playerID, Name: s.Name, Value: s.Value}
}
