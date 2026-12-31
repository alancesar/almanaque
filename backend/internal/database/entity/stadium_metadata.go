package entity

import (
	"database/sql"

	"almanaque/pkg/football"
)

type (
	// StadiumMetadata holds the curated stadium_metadata columns joined onto
	// stadium read queries. Only the ones that show the photo read its credit.
	StadiumMetadata struct {
		Capacity        sql.NullInt64   `db:"capacity"`
		OpenedYear      sql.NullInt64   `db:"opened_year"`
		Latitude        sql.NullFloat64 `db:"latitude"`
		Longitude       sql.NullFloat64 `db:"longitude"`
		PhotoURL        sql.NullString  `db:"photo_url"`
		PhotoSourceURL  sql.NullString  `db:"photo_source_url"`
		PhotoAuthor     sql.NullString  `db:"photo_author"`
		PhotoLicense    sql.NullString  `db:"photo_license"`
		PhotoLicenseURL sql.NullString  `db:"photo_license_url"`
	}
)

func (m StadiumMetadata) applyTo(stadium *football.Stadium) {
	stadium.Capacity = uintVal(m.Capacity)
	stadium.OpenedYear = uintVal(m.OpenedYear)
	stadium.Location = locationOf(m.Latitude, m.Longitude)
	stadium.PhotoURL = m.PhotoURL.String

	if m.PhotoURL.Valid && m.PhotoSourceURL.Valid && m.PhotoLicense.Valid {
		stadium.PhotoCredit = &football.PhotoCredit{
			Author:     m.PhotoAuthor.String,
			SourceURL:  m.PhotoSourceURL.String,
			License:    m.PhotoLicense.String,
			LicenseURL: m.PhotoLicenseURL.String,
		}
	}
}
