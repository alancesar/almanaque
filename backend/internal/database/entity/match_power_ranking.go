package entity

import (
	"database/sql"

	"fifa-dataset/pkg/football"
)

type (
	// MatchPowerRanking is the database row of the match_power_ranking table:
	// one player's score and rank in one category of a match.
	MatchPowerRanking struct {
		MatchID        uint          `db:"match_id"`
		PlayerID       uint          `db:"player_id"`
		Category       string        `db:"category"`
		TeamID         uint          `db:"team_id"`
		Score          float64       `db:"score"`
		Rank           uint          `db:"rank"`
		RankChange     sql.NullInt64 `db:"rank_change"`
		RankWithinTeam sql.NullInt64 `db:"rank_within_team"`
	}
)

// NewMatchPowerRanking maps a player's power ranking entry in a match to its
// database row.
func NewMatchPowerRanking(matchID uint, e football.PowerRankingEntry) MatchPowerRanking {
	return MatchPowerRanking{
		MatchID:        matchID,
		PlayerID:       e.PlayerID,
		Category:       e.Category,
		TeamID:         e.TeamID,
		Score:          e.Score,
		Rank:           e.Rank,
		RankChange:     nullIntPtr(e.RankChange),
		RankWithinTeam: nullUintPtr(e.RankWithinTeam),
	}
}

// ToDomain maps the row to a power ranking entry.
func (r MatchPowerRanking) ToDomain() football.PowerRankingEntry {
	return football.PowerRankingEntry{
		PlayerID:       r.PlayerID,
		TeamID:         r.TeamID,
		Category:       r.Category,
		Score:          r.Score,
		Rank:           r.Rank,
		RankChange:     intPtr(r.RankChange),
		RankWithinTeam: uintPtr(r.RankWithinTeam),
	}
}
