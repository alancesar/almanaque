package entity

import (
	"database/sql"
	"time"

	"fifa-dataset/pkg/football"
)

type (
	// Stadium is the database row of the stadium table, optionally enriched
	// with curated attributes from stadium_metadata on read queries.
	Stadium struct {
		StadiumID uint          `db:"stadium_id"`
		Name      string        `db:"name"`
		CityID    sql.NullInt64 `db:"city_id"`
		StadiumMetadata
		CreatedAt time.Time `db:"created_at"`
		UpdatedAt time.Time `db:"updated_at"`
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

	s.applyTo(&stadium)

	return stadium
}
