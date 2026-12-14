package football

import "slices"

// Names of the fdh-api season metrics the team rankings read.
const (
	StatPossession    = "Possession"
	StatGoalsConceded = "GoalsConceded"

	// UnitPercent is the unit of the possession ranking. The season statistics
	// already carry a percentage (57.9), unlike the match ones, which are a
	// fraction (0.60).
	UnitPercent = "%"
)

type (
	// TeamStatMetric is one season team ranking built from the fdh-api
	// statistics: the public key of the route, the FIFA names that carry it, its
	// unit, whether the served value is averaged per match played (a total
	// over a running edition favours the teams that played more) and whether a
	// lower value is the better one (goals conceded).
	TeamStatMetric struct {
		Key       string
		Names     []string
		Unit      string
		PerMatch  bool
		Ascending bool
	}

	// TeamStatRankingEntry is one line of a season team ranking. Value is what
	// the ranking orders by, in the metric's unit; Total is the season total,
	// set only for a per-match metric.
	TeamStatRankingEntry struct {
		Rank          uint    `json:"rank"`
		Team          Team    `json:"team"`
		MatchesPlayed uint    `json:"matches_played"`
		Value         float64 `json:"value"`
		Total         float64 `json:"total,omitempty"`
	}

	// TeamStatRanking is a season team ranking with the metric it ranks, so the
	// caller knows the unit and whether the value is a per-match average.
	TeamStatRanking struct {
		Metric   string                 `json:"metric"`
		Unit     string                 `json:"unit"`
		PerMatch bool                   `json:"per_match"`
		Entries  []TeamStatRankingEntry `json:"entries"`
	}
)

// Rank turns the raw season values of the teams (as FIFA sends them, with the
// matches each played) into the ranking of the metric: values converted to its
// unit, per match when it asks for it, best first, ties broken by the team ID.
// A team with no matches played has no per-match value and is left out, and so
// is a zero where a higher value is the better one: FIFA sends zeros for a
// metric it does not track in the edition.
func (m TeamStatMetric) Rank(raw []TeamStatRankingEntry) []TeamStatRankingEntry {
	entries := make([]TeamStatRankingEntry, 0, len(raw))

	for _, e := range raw {
		value := e.Value
		if m.Unit == UnitKilometers {
			value /= metersPerKilometer
		}

		if (!m.Ascending && value <= 0) || (m.PerMatch && e.MatchesPlayed == 0) {
			continue
		}

		if m.PerMatch {
			e.Total, e.Value = value, value/float64(e.MatchesPlayed)
		} else {
			e.Value = value
		}

		entries = append(entries, e)
	}

	slices.SortFunc(entries, func(a, b TeamStatRankingEntry) int {
		switch {
		case a.Value != b.Value && m.Ascending == (a.Value < b.Value):
			return -1
		case a.Value != b.Value:
			return 1
		default:
			return int(a.Team.TeamID) - int(b.Team.TeamID)
		}
	})

	for i := range entries {
		entries[i].Rank = uint(i + 1)
	}

	return entries
}

// TeamStatMetrics returns every season team ranking the API serves, in display
// order.
func TeamStatMetrics() []TeamStatMetric {
	return []TeamStatMetric{
		{Key: "xg", Names: []string{StatXG}, Unit: UnitCount, PerMatch: true},
		{Key: "distance", Names: []string{StatTotalDistance}, Unit: UnitKilometers, PerMatch: true},
		{Key: "possession", Names: []string{StatPossession}, Unit: UnitPercent},
		{Key: "goals-conceded", Names: []string{StatGoalsConceded}, Unit: UnitCount, PerMatch: true, Ascending: true},
	}
}

// ParseTeamStatMetric returns the team ranking served under key, and false for
// a key the API does not know.
func ParseTeamStatMetric(key string) (TeamStatMetric, bool) {
	for _, m := range TeamStatMetrics() {
		if m.Key == key {
			return m, true
		}
	}

	return TeamStatMetric{}, false
}
