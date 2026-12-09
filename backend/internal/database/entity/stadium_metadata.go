package entity

import (
	"database/sql"

	"fifa-dataset/pkg/football"
)

type (
	// StadiumMetadata holds the curated stadium_metadata columns joined onto
	// stadium read queries.
	StadiumMetadata struct {
		Capacity   sql.NullInt64   `db:"capacity"`
		OpenedYear sql.NullInt64   `db:"opened_year"`
		Latitude   sql.NullFloat64 `db:"latitude"`
		Longitude  sql.NullFloat64 `db:"longitude"`
		PhotoURL   sql.NullString  `db:"photo_url"`
	}
)

func (m StadiumMetadata) applyTo(stadium *football.Stadium) {
	stadium.Capacity = uintVal(m.Capacity)
	stadium.OpenedYear = uintVal(m.OpenedYear)
	stadium.Location = locationOf(m.Latitude, m.Longitude)
	stadium.PhotoURL = m.PhotoURL.String
}
