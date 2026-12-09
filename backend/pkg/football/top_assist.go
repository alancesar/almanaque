package football

type (
	// TopAssist is a player's line in a season's assists table, derived from
	// ingested match timeline assists (falling back to FIFA's scoring table for
	// editions without timeline assist events).
	TopAssist struct {
		SeasonID      uint `json:"season_id"`
		PlayerID      uint `json:"player_id"`
		TeamID        uint `json:"team_id"`
		Rank          uint `json:"rank"`
		MatchesPlayed uint `json:"matches_played"`
		MinutesPlayed uint `json:"minutes_played"`
		Goals         uint `json:"goals"`
		Assists       uint `json:"assists"`
	}

	// TopAssistEntry is a TopAssist with the player and team it names, for
	// display.
	TopAssistEntry struct {
		TopAssist
		Player Player `json:"player"`
		Team   Team   `json:"team"`
	}
)
