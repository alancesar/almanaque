package entity

import (
	"database/sql"

	"almanaque/pkg/job"
)

type (
	// StadiumPhoto is a stadium of a season with its source photo URL and,
	// LEFT JOINed, the record of its last download attempt.
	StadiumPhoto struct {
		StadiumID     uint           `db:"stadium_id"`
		Name          string         `db:"name"`
		PhotoURL      sql.NullString `db:"photo_url"`
		Status        sql.NullString `db:"status"`
		LastError     sql.NullString `db:"last_error"`
		Attempts      sql.NullInt64  `db:"attempts"`
		LastAttemptAt sql.NullTime   `db:"last_attempt_at"`
		UpdatedAt     sql.NullTime   `db:"photo_updated_at"`
	}
)

// ToDomain maps the row to its domain entity. The status is left Missing,
// NoSource or Failed from what the database knows; whether the file is stored
// is up to the photo store, so the usecase resolves it.
func (p StadiumPhoto) ToDomain() job.StadiumPhoto {
	photo := job.StadiumPhoto{
		StadiumID:     p.StadiumID,
		Name:          p.Name,
		PhotoURL:      p.PhotoURL.String,
		Downloaded:    p.PhotoURL.String != "" && p.UpdatedAt.Valid,
		Attempts:      uintVal(p.Attempts),
		LastAttemptAt: p.LastAttemptAt.Time,
		LastError:     p.LastError.String,
	}

	switch {
	case p.Status.String == "failed":
		photo.Status = job.PhotoFailed
	case photo.PhotoURL == "":
		photo.Status = job.PhotoNoSource
	default:
		photo.Status = job.PhotoMissing
	}

	return photo
}
