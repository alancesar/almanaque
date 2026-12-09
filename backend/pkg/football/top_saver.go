package football

type (
	// TopSaver is a goalkeeper's line in a season's saves table.
	TopSaver struct {
		PlayerRanking
		Saves     uint    `json:"saves"`
		SavesRate float64 `json:"saves_rate"`
	}

	// TopSaverEntry is a TopSaver with the player and team it names, for
	// display.
	TopSaverEntry struct {
		TopSaver
		Player Player `json:"player"`
		Team   Team   `json:"team"`
	}
)
