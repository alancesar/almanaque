package event

// PlayerPhotosDownloadRequested is the Type of the command published when an
// admin asks to download the photos of the players.
const (
	PlayerPhotosDownloadRequested Type = "PLAYER_PHOTOS_DOWNLOAD_REQUESTED"
)

type (
	// PlayerPhotosDownloadRun is the payload carried by a
	// PlayerPhotosDownloadRequested command.
	PlayerPhotosDownloadRun struct {
		// RunID is the admin_job_run row the worker reports its result on.
		RunID uint `json:"run_id"`
	}

	// PlayerPhotosDownload is the envelope published to request the download of
	// the photos of the players.
	PlayerPhotosDownload struct {
		Type    Type                    `json:"type"`
		Payload PlayerPhotosDownloadRun `json:"payload"`
	}
)
