package football

type (
	// TopScorer is a player's line in a season's scoring table. Goals leave
	// out penalty shootout kicks.
	TopScorer struct {
		SeasonID uint `json:"season_id"`
		PlayerID uint `json:"player_id"`
		TeamID   uint `json:"team_id"`
		// Rank is FIFA's position in the table; players level on goals share
		// a rank.
		Rank             uint `json:"rank"`
		MatchesPlayed    uint `json:"matches_played"`
		MinutesPlayed    uint `json:"minutes_played"`
		Goals            uint `json:"goals"`
		Assists          uint `json:"assists"`
		PenaltyGoals     uint `json:"penalty_goals"`
		Attempts         uint `json:"attempts"`
		AttemptsOnTarget uint `json:"attempts_on_target"`
	}

	// TopScorerEntry is a TopScorer with the player and team it names, for
	// display.
	TopScorerEntry struct {
		TopScorer
		Player Player `json:"player"`
		Team   Team   `json:"team"`
	}
)
