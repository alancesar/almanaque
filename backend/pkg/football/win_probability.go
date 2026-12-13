package football

import (
	"math"
	"time"
)

const (
	// rankingScale is the points difference that is worth a factor of ten in
	// strength: FIFA's own divisor in its Elo-style ranking formula.
	rankingScale = 600.0

	// drawNu sets how likely a draw is among evenly matched sides. It was fitted
	// by log loss on the 264 Women's World Cup matches of 2003–2023 (best 0.43,
	// flat between 0.4 and 0.5), so it is in-sample, one parameter.
	drawNu = 0.45
)

type (
	// Probability is how likely each outcome of a match is, from the home side's
	// view: the result of the regular score (extra time included, shootout
	// kicks not). The three add up to one.
	Probability struct {
		Home float64 `json:"home"`
		Draw float64 `json:"draw"`
		Away float64 `json:"away"`
	}

	// MatchProbability is the probability of an upcoming match with the
	// ranking points it came from.
	MatchProbability struct {
		MatchID    uint `json:"match_id"`
		HomeTeamID uint `json:"home_team_id"`
		AwayTeamID uint `json:"away_team_id"`
		Probability
		HomePoints float64 `json:"home_points"`
		AwayPoints float64 `json:"away_points"`
		// PublishedAt is the oldest publication of the two rankings used.
		PublishedAt time.Time `json:"published_at"`
	}
)

// WinProbability returns the odds of each outcome of a match from the FIFA
// ranking points of both sides, with a Davidson draw model over the strength
// ratio 10^((home-away)/600). It has no home advantage: most World Cup venues
// are neutral.
func WinProbability(homePoints, awayPoints float64) Probability {
	strength := math.Pow(10, (homePoints-awayPoints)/rankingScale)
	root := math.Sqrt(strength)
	total := strength + 1 + drawNu*root

	return Probability{
		Home: strength / total,
		Draw: drawNu * root / total,
		Away: 1 / total,
	}
}
