package event

// StadiumPhotosDownloadRequested is the Type of the command published when an
// admin asks to download the photos of a season's stadiums.
const (
	StadiumPhotosDownloadRequested Type = "STADIUM_PHOTOS_DOWNLOAD_REQUESTED"
)

type (
	// StadiumPhotosDownloadRun is the payload carried by a
	// StadiumPhotosDownloadRequested command.
	StadiumPhotosDownloadRun struct {
		// RunID is the admin_job_run row the worker reports its result on.
		RunID uint `json:"run_id"`
		// SeasonID is zero for the stadiums of every season.
		SeasonID uint `json:"season_id"`
		// StadiumID narrows the run to one stadium, downloading its photo even
		// when one is stored; zero downloads the ones the season is missing.
		StadiumID uint `json:"stadium_id"`
	}

	// StadiumPhotosDownload is the envelope published to request the download
	// of a season's stadium photos.
	StadiumPhotosDownload struct {
		Type    Type                     `json:"type"`
		Payload StadiumPhotosDownloadRun `json:"payload"`
	}
)
