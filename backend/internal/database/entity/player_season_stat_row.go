package entity

type (
	// PlayerSeasonStatRow is one metric of a player in one season, joined to
	// the season and to the player's squad that season. It is a read model, not
	// a table.
	PlayerSeasonStatRow struct {
		SeasonID      uint    `db:"season_id"`
		CompetitionID uint    `db:"competition_id"`
		Year          uint    `db:"year"`
		TeamID        uint    `db:"team_id"`
		Name          string  `db:"name"`
		Value         float64 `db:"value"`
	}
)
