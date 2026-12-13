package entity

import "fifa-dataset/pkg/football"

type (
	// SeasonPlayerStat is the database row of the season_player_stat table: one
	// metric of one player over a season.
	SeasonPlayerStat struct {
		SeasonID uint    `db:"season_id"`
		PlayerID uint    `db:"player_id"`
		Name     string  `db:"name"`
		Value    float64 `db:"value"`
	}
)

// NewSeasonPlayerStat maps one metric of a player over a season to its database row.
func NewSeasonPlayerStat(seasonID, playerID uint, s football.Statistic) SeasonPlayerStat {
	return SeasonPlayerStat{SeasonID: seasonID, PlayerID: playerID, Name: s.Name, Value: s.Value}
}
