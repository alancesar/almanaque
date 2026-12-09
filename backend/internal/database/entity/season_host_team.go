package entity

type (
	// SeasonHostTeam is the database row of the season host team table.
	SeasonHostTeam struct {
		SeasonID uint `db:"season_id"`
		TeamID   uint `db:"team_id"`
	}
)
