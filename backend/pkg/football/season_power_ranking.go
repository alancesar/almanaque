package football

import "slices"

type (
	// SeasonPowerRankingEntry is one player's line of a season power ranking
	// category, with the player and team resolved.
	SeasonPowerRankingEntry struct {
		Rank   uint    `json:"rank"`
		Player Player  `json:"player"`
		Team   Team    `json:"team"`
		Score  float64 `json:"score"`
		// RankChange is the move since the previous round; nil when FIFA sends
		// none, which is not the same as 0 (no move).
		RankChange *int `json:"rank_change,omitempty"`
	}

	// SeasonPowerRanking is the top of one power ranking category of a season.
	// Entries is empty for an edition FIFA publishes no power ranking for.
	SeasonPowerRanking struct {
		Category string                    `json:"category"`
		Entries  []SeasonPowerRankingEntry `json:"entries"`
	}
)

// PowerRankingCategories returns the categories of a power ranking, outfield
// ones first.
func PowerRankingCategories() []string {
	return []string{
		PowerRankingAttacking,
		PowerRankingDefensive,
		PowerRankingCreativity,
		PowerRankingInPossession,
		PowerRankingDefendingTheGoal,
	}
}

// IsPowerRankingCategory reports whether category is one FIFA ranks players on.
func IsPowerRankingCategory(category string) bool {
	return slices.Contains(PowerRankingCategories(), category)
}
