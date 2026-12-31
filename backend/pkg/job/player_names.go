package job

type (
	// PlayerNames are the curated names of a player, and the player's IDs where they
	// come from. What is empty is unknown.
	PlayerNames struct {
		PlayerID   uint
		FjelstulID string
		WikidataID string
		Name       string
		ShortName  string
		FullName   string
	}

	// PlayerNamesImport is what storing a file of names did.
	PlayerNamesImport struct {
		// Players is how many players the file has.
		Players uint `json:"players"`
	}
)
