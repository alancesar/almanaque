package football

import (
	"errors"
	"time"
)

// StadiumPhotoStatus values: where a stadium's photo stands.
const (
	PhotoMissing  StadiumPhotoStatus = 0
	PhotoStored   StadiumPhotoStatus = 1
	PhotoFailed   StadiumPhotoStatus = 2
	PhotoNoSource StadiumPhotoStatus = 3
)

var (
	// ErrRateLimited is what a photo source returns when it answers 429; the
	// download is worth one retry after a pause.
	ErrRateLimited = errors.New("rate limited")
)

type (
	// StadiumPhotoStatus says where a stadium's photo stands.
	StadiumPhotoStatus uint

	// StadiumPhoto is a stadium of a season with the state of its photo and its
	// last download attempt, as the admin lists it.
	StadiumPhoto struct {
		StadiumID uint               `json:"stadium_id"`
		Name      string             `json:"name"`
		Status    StadiumPhotoStatus `json:"status"`
		// PhotoURL is where the photo is downloaded from; empty when the
		// stadium has no source.
		PhotoURL string `json:"photo_url"`
		// Attempts counts the downloads tried; LastAttemptAt is zero and
		// LastError empty when none was.
		Attempts      uint      `json:"attempts"`
		LastAttemptAt time.Time `json:"last_attempt_at"`
		LastError     string    `json:"last_error"`
	}

	// SeasonStadiumPhotos is the photo state of the stadiums of a season's
	// matches and the last run that downloaded them.
	SeasonStadiumPhotos struct {
		SeasonID uint           `json:"season_id"`
		Photos   []StadiumPhoto `json:"photos"`
		// LastRun is nil when no download was ever requested.
		LastRun *JobRun `json:"last_run"`
	}

	// StadiumPhotosResult is what a download run did: photos fetched, stadiums
	// skipped because the photo was already stored, and downloads that failed.
	StadiumPhotosResult struct {
		Downloaded uint `json:"downloaded"`
		Skipped    uint `json:"skipped"`
		Failed     uint `json:"failed"`
	}
)

func (s StadiumPhotoStatus) String() string {
	switch s {
	case PhotoMissing:
		return "missing"
	case PhotoStored:
		return "stored"
	case PhotoFailed:
		return "failed"
	case PhotoNoSource:
		return "no_source"
	default:
		return "Unknown"
	}
}
