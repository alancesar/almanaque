package entity

type (
	// SeasonQualifiedTeam is the database row of the season qualified team table.
	SeasonQualifiedTeam struct {
		SeasonID uint `db:"season_id"`
		TeamID   uint `db:"team_id"`
	}
)
