package entity

type (
	// SeasonPlayerStatRanking is one line of a season ranking read from
	// season_player_stat: the value of the ranked metric with the minutes and
	// matches the player has on record. It is a read model, not a table.
	SeasonPlayerStatRanking struct {
		PlayerID      uint    `db:"player_id"`
		TeamID        uint    `db:"team_id"`
		Value         float64 `db:"value"`
		MinutesPlayed float64 `db:"minutes_played"`
		MatchesPlayed uint    `db:"matches_played"`
	}
)
