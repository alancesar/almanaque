package job

import "almanaque/pkg/football"

type (
	// PlayerPhotoSource is where the photo of a player is downloaded from and who
	// to credit for it. An empty URL takes the player's photo away.
	PlayerPhotoSource struct {
		PlayerID uint
		URL      string
		Credit   football.PhotoCredit
	}

	// PlayerPhoto is a stored player with the state of the photo from Wikimedia
	// Commons.
	PlayerPhoto struct {
		PlayerID uint
		Name     string
		// URL is empty when the player has no photo there.
		URL string
		// Downloaded is whether the image at URL was stored; the file may be gone
		// since.
		Downloaded bool
		// Error is why the last download failed; empty when it did not.
		Error string
	}

	// PlayerPhotoFailure is a photo whose last download failed.
	PlayerPhotoFailure struct {
		PlayerID uint   `json:"player_id"`
		Name     string `json:"name"`
		Error    string `json:"error"`
	}

	// PlayerPhotosStatus counts the stored players by photo. Each one is in a
	// single count.
	PlayerPhotosStatus struct {
		// FIFA and Commons are the players with a photo, by where it is from.
		FIFA    uint `json:"fifa"`
		Commons uint `json:"commons"`
		// Pending are the photos not tried yet, Failed the ones whose last
		// download failed.
		Pending uint `json:"pending"`
		Failed  uint `json:"failed"`
		// NoSource are the players with no photo anywhere.
		NoSource uint `json:"no_source"`
		// Failures are the first of the Failed ones, by name.
		Failures []PlayerPhotoFailure `json:"failures"`
		// LastRun is nil when no download was ever requested.
		LastRun *Run `json:"last_run"`
	}

	// PlayerPhotosImport is what storing a file of photo sources did.
	PlayerPhotosImport struct {
		// Run is the download queued for them.
		Run Run `json:"run"`
		// Players is how many of the file's players were updated, and Unknown how
		// many were left out for having no player_metadata.
		Players uint `json:"players"`
		Unknown uint `json:"unknown"`
	}

	// PlayerPhotosResult is what a download run did: photos fetched, players
	// skipped because they have a photo already, and downloads that failed.
	PlayerPhotosResult struct {
		Downloaded uint `json:"downloaded"`
		Skipped    uint `json:"skipped"`
		Failed     uint `json:"failed"`
		// RateLimited is whether the run stopped before the end because the source
		// kept refusing the requests.
		RateLimited bool `json:"rate_limited"`
	}
)
