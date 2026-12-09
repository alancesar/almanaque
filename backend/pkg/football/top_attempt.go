package football

type (
	// TopAttempt is a player's line in a season's attempts table.
	TopAttempt struct {
		PlayerRanking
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
