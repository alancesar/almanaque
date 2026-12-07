package entity

type (
	// SeasonHost is the row ListSeasons reads to find a season's host
	// countries: the season and a country holding some of its matches. It is a
	// query result, not a table of its own.
	SeasonHost struct {
		SeasonID    uint   `db:"season_id"`
		CountryCode string `db:"country_code"`
	}
)
