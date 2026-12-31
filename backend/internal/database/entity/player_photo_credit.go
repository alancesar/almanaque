package entity

import (
	"database/sql"

	"almanaque/pkg/football"
)

type (
	// PlayerPhotoCredit is the credit of a Wikimedia Commons photo, from
	// player_metadata.
	PlayerPhotoCredit struct {
		SourceURL  string         `db:"photo_source_url"`
		Author     sql.NullString `db:"photo_author"`
		License    string         `db:"photo_license"`
		LicenseURL sql.NullString `db:"photo_license_url"`
	}
)

// ToDomain maps the row to its domain entity.
func (p PlayerPhotoCredit) ToDomain() football.PhotoCredit {
	return football.PhotoCredit{
		Author:     p.Author.String,
		SourceURL:  p.SourceURL,
		License:    p.License,
		LicenseURL: p.LicenseURL.String,
	}
}
