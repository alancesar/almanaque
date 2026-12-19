package entity

import (
	"database/sql"

	"almanaque/pkg/football"
)

type (
	// Stadium is the database row of the stadium table, optionally enriched
	// with curated attributes from stadium_metadata and its city and country
	// on read queries.
	Stadium struct {
		StadiumID uint          `db:"stadium_id"`
		Name      string        `db:"name"`
		CityID    sql.NullInt64 `db:"city_id"`
		StadiumMetadata
		StadiumPlace
		Timestamps
	}
)

// NewStadium maps the domain stadium to its database row.
func NewStadium(s football.Stadium) Stadium {
	return Stadium{
		StadiumID: s.StadiumID,
		Name:      s.Name,
		CityID:    nullUint(s.CityID),
	}
}

// ToDomain maps the database row back to its domain entity.
func (s Stadium) ToDomain() football.Stadium {
	stadium := football.Stadium{
		StadiumID: s.StadiumID,
		Name:      s.Name,
		CityID:    uintVal(s.CityID),
	}

	s.StadiumMetadata.applyTo(&stadium)
	s.StadiumPlace.applyTo(&stadium)

	return stadium
}
