package entity

import (
	"database/sql"

	"almanaque/pkg/job"
)

type (
	// StadiumMetadataRow is the whole row of the stadium_metadata table, as it is
	// written.
	StadiumMetadataRow struct {
		StadiumID uint `db:"stadium_id"`
		StadiumMetadata
	}
)

// NewStadiumMetadataRow maps the domain entity to its database row.
func NewStadiumMetadataRow(m job.StadiumMetadata) StadiumMetadataRow {
	row := StadiumMetadataRow{
		StadiumID: m.StadiumID,
		StadiumMetadata: StadiumMetadata{
			Capacity:        nullUint(m.Capacity),
			OpenedYear:      nullUint(m.OpenedYear),
			PhotoURL:        nullString(m.PhotoURL),
			PhotoSourceURL:  nullString(m.Credit.SourceURL),
			PhotoAuthor:     nullString(m.Credit.Author),
			PhotoLicense:    nullString(m.Credit.License),
			PhotoLicenseURL: nullString(m.Credit.LicenseURL),
		},
	}

	if m.Location != nil {
		row.Latitude = sql.NullFloat64{Float64: m.Location.Latitude, Valid: true}
		row.Longitude = sql.NullFloat64{Float64: m.Location.Longitude, Valid: true}
	}

	return row
}
