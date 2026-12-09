package football

type (
	// TopSaver is a goalkeeper's line in a season's saves table.
	TopSaver struct {
		SeasonID uint `json:"season_id"`
		PlayerID uint `json:"player_id"`
		TeamID   uint `json:"team_id"`
		// Rank is FIFA's position in the table, stored as returned.
		Rank          uint    `json:"rank"`
		MatchesPlayed uint    `json:"matches_played"`
		MinutesPlayed uint    `json:"minutes_played"`
		Saves         uint    `json:"saves"`
		SavesRate     float64 `json:"saves_rate"`
	}

	// TopSaverEntry is a TopSaver with the player and team it names, for
	// display.
	TopSaverEntry struct {
		TopSaver
		Player Player `json:"player"`
		Team   Team   `json:"team"`
	}
)
