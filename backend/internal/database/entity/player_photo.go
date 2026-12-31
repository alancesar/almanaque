package entity

import (
	"database/sql"

	"almanaque/pkg/job"
)

type (
	// PlayerPhoto is a player with, LEFT JOINed, the state of the photo in
	// player_metadata.
	PlayerPhoto struct {
		PlayerID     uint           `db:"player_id"`
		Name         string         `db:"name"`
		URL          sql.NullString `db:"photo_url"`
		DownloadedAt sql.NullTime   `db:"photo_downloaded_at"`
		Error        sql.NullString `db:"photo_error"`
	}
)

// ToDomain maps the row to its domain entity.
func (p PlayerPhoto) ToDomain() job.PlayerPhoto {
	return job.PlayerPhoto{
		PlayerID:   p.PlayerID,
		Name:       p.Name,
		URL:        p.URL.String,
		Downloaded: p.DownloadedAt.Valid,
		Error:      p.Error.String,
	}
}
