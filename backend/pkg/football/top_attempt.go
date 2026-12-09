package football

type (
	// TopAttempt is a player's line in a season's attempts table.
	TopAttempt struct {
		SeasonID uint `json:"season_id"`
		PlayerID uint `json:"player_id"`
		TeamID   uint `json:"team_id"`
		// Rank is FIFA's position in the table, stored as returned.
		Rank              uint `json:"rank"`
		MatchesPlayed     uint `json:"matches_played"`
		MinutesPlayed     uint `json:"minutes_played"`
		Attempts          uint `json:"attempts"`
		AttemptsOnTarget  uint `json:"attempts_on_target"`
		AttemptsOffTarget uint `json:"attempts_off_target"`
		AttemptsWoodwork  uint `json:"attempts_woodwork"`
		AttemptsBlocked   uint `json:"attempts_blocked"`
	}

	// TopAttemptEntry is a TopAttempt with the player and team it names, for
	// display.
	TopAttemptEntry struct {
		TopAttempt
		Player Player `json:"player"`
		Team   Team   `json:"team"`
	}
)
