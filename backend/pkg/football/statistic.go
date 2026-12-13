package football

// Power ranking categories. Outfield players are scored on the first three,
// goalkeepers on the last two.
const (
	PowerRankingAttacking        = "attacking"
	PowerRankingDefensive        = "defensive"
	PowerRankingCreativity       = "creativity"
	PowerRankingInPossession     = "in_possession"
	PowerRankingDefendingTheGoal = "defending_the_goal"
)

type (
	// Statistic is one named metric. The set of names is open — FIFA adds and
	// drops metrics between editions (110 per team in 2022, 141 in 2026) — so
	// a name the code has never seen is data, not an error.
	Statistic struct {
		Name  string  `json:"name"`
		Value float64 `json:"value"`
	}

	// TeamStatistics is the metrics of one team. TeamID is 0 for the entry
	// FIFA files under the key -1, which is not a team (it carries a single
	// metric, Possession, and looks like the contested possession).
	TeamStatistics struct {
		TeamID     uint        `json:"team_id"`
		Statistics []Statistic `json:"statistics"`
	}

	// PlayerStatistics is the metrics of one player.
	PlayerStatistics struct {
		PlayerID   uint        `json:"player_id"`
		Statistics []Statistic `json:"statistics"`
	}

	// MatchStatistics is the advanced statistics of one match. Every list is
	// empty when FIFA has no data for it.
	MatchStatistics struct {
		MatchID      uint               `json:"match_id"`
		Teams        []TeamStatistics   `json:"teams"`
		Players      []PlayerStatistics `json:"players"`
		PowerRanking PowerRanking       `json:"power_ranking"`
	}

	// SeasonStatistics is the advanced statistics of a whole season: every team
	// and every player, accumulated over the matches played so far. The power
	// ranking exists for the 2026 World Cup only.
	SeasonStatistics struct {
		SeasonID     uint               `json:"season_id"`
		Teams        []TeamStatistics   `json:"teams"`
		Players      []PlayerStatistics `json:"players"`
		PowerRanking PowerRanking       `json:"power_ranking"`
	}

	// PowerRankingEntry is one player's score and rank in one power ranking
	// category. The ranks are positions across all the players of the match or
	// season, RankWithinTeam among the player's own team.
	PowerRankingEntry struct {
		PlayerID uint    `json:"player_id"`
		TeamID   uint    `json:"team_id"`
		Category string  `json:"category"`
		Score    float64 `json:"score"`
		Rank     uint    `json:"rank"`
		// RankChange is the move since the previous round; nil when FIFA
		// sends none, which is not the same as 0 (no move).
		RankChange *int `json:"rank_change,omitempty"`
		// RankWithinTeam is nil for goalkeepers, which FIFA does not rank
		// within their team.
		RankWithinTeam *uint `json:"rank_within_team,omitempty"`
	}

	// PowerRanking is FIFA's performance ranking of a match or a season, one
	// entry per player and category. It is empty when FIFA has none.
	PowerRanking struct {
		Entries []PowerRankingEntry `json:"entries"`
	}
)
