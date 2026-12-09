package football

type (
	// PlayerRanking holds the common identification, rank and appearance fields
	// shared by every seasonal player ranking table.
	PlayerRanking struct {
		SeasonID uint `json:"season_id"`
		PlayerID uint `json:"player_id"`
		TeamID   uint `json:"team_id"`
		// Rank is FIFA's position in the table, stored as returned (or derived
		// by SQL RANK for timeline-based assists). Its tie-break between
		// players level on the headline metric is FIFA's and differs per
		// edition, so don't derive it from the metric.
		Rank          uint `json:"rank"`
		MatchesPlayed uint `json:"matches_played"`
		MinutesPlayed uint `json:"minutes_played"`
	}
)
