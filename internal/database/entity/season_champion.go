package entity

type (
	// SeasonChampion is the row ListSeasons reads to find a season's winner:
	// the season and the team that won its last knockout match. It is a query
	// result, not a table of its own.
	SeasonChampion struct {
		SeasonID uint `db:"season_id"`
		TeamID   uint `db:"team_id"`
	}
)
