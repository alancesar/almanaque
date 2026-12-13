package entity

import (
	"database/sql"

	"fifa-dataset/pkg/football"
)

type (
	// SeasonPowerRanking is the database row of the season_power_ranking table:
	// one player's score and rank in one category of a season.
	SeasonPowerRanking struct {
		SeasonID       uint          `db:"season_id"`
		PlayerID       uint          `db:"player_id"`
		Category       string        `db:"category"`
		TeamID         uint          `db:"team_id"`
		Score          float64       `db:"score"`
		Rank           uint          `db:"rank"`
		RankChange     sql.NullInt64 `db:"rank_change"`
		RankWithinTeam sql.NullInt64 `db:"rank_within_team"`
	}
)

// NewSeasonPowerRanking maps a player's power ranking entry in a season to its
// database row.
func NewSeasonPowerRanking(seasonID uint, e football.PowerRankingEntry) SeasonPowerRanking {
	return SeasonPowerRanking{
		SeasonID:       seasonID,
		PlayerID:       e.PlayerID,
		Category:       e.Category,
		TeamID:         e.TeamID,
		Score:          e.Score,
		Rank:           e.Rank,
		RankChange:     nullIntPtr(e.RankChange),
		RankWithinTeam: nullUintPtr(e.RankWithinTeam),
	}
}
