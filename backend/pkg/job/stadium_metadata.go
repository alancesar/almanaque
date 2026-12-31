package job

import "almanaque/pkg/football"

type (
	// StadiumMetadata is what FIFA does not say about a stadium. What is zero is
	// unknown.
	StadiumMetadata struct {
		StadiumID  uint
		Capacity   uint
		OpenedYear uint
		Location   *football.Location
		// PhotoURL is where the photo is downloaded from and Credit who to credit
		// for it.
		PhotoURL string
		Credit   football.PhotoCredit
	}

	// StadiumsImport is what storing a file of stadiums did.
	StadiumsImport struct {
		// Run is the download queued for their photos.
		Run Run `json:"run"`
		// Stadiums is how many stadiums the file has.
		Stadiums uint `json:"stadiums"`
	}
)
