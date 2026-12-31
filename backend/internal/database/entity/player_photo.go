package entity

import (
	"database/sql"

	"almanaque/pkg/football"
)

type (
	// PlayerPhoto is a player_photo row: the credit of a Wikimedia Commons photo.
	PlayerPhoto struct {
		PlayerID   uint           `db:"player_id"`
		SourceURL  string         `db:"source_url"`
		Author     sql.NullString `db:"author"`
		License    string         `db:"license"`
		LicenseURL sql.NullString `db:"license_url"`
	}
)

// ToDomain maps the row to its domain entity.
func (p PlayerPhoto) ToDomain() football.PhotoCredit {
	return football.PhotoCredit{
		Author:     p.Author.String,
		SourceURL:  p.SourceURL,
		License:    p.License,
		LicenseURL: p.LicenseURL.String,
	}
}
