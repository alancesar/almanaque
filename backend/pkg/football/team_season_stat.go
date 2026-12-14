package football

import "slices"

// Names of the fdh-api season metrics the team rankings read.
const (
	StatPossession         = "Possession"
	StatGoalsConceded      = "GoalsConceded"
	StatThreat             = "Threat"
	StatPitchControl       = "PitchControl"
	StatForcedTurnovers    = "ForcedTurnovers"
	StatSprints            = "Sprints"
	StatHighSpeedRunning   = "DistanceHighSpeedRunning"
	StatHighSpeedSprinting = "DistanceHighSpeedSprinting"

	// UnitPercent is the unit of the possession ranking. The season statistics
	// already carry a percentage (57.9), unlike the match ones, which are a
	// fraction (0.60).
	UnitPercent = "%"
	// UnitScore is the unit of the metrics FIFA does not document one for (the
	// phases of play and the threat): only the order between teams means
	// something.
	UnitScore = "score"

	// Families of the team profile, in display order. A metric with no group
	// is a ranking only: it is not part of the profile.
	TeamStatGroupThreat     = "threat"
	TeamStatGroupPhysical   = "physical"
	TeamStatGroupLinebreaks = "linebreaks"
	TeamStatGroupPhases     = "phases"
)

// linebreakStats and phaseStats are the fdh-api names of the profile's
// linebreak and phase-of-play metrics, by the suffix of their public key. The
// phases are listed in the order the profile shows them: build-up and
// progression first, then the blocks, the pressing and the transitions.
var (
	linebreakStats = []struct{ key, name string }{
		{"attempted", "LinebreaksAttempted"},
		{"completed", "LinebreaksAttemptedCompleted"},
		{"under-pressure", "LinebreaksCompletedUnderPressure"},
		{"all-lines", "LinebreaksAttemptedAllLines"},
	}

	phaseStats = []struct{ key, name string }{
		{"build-up-unopposed", "PhaseAggregateBuildUpUnopposed"},
		{"build-up-opposed", "PhaseAggregateBuildUpOpposed"},
		{"progression", "PhaseAggregateProgression"},
		{"final-third", "PhaseAggregateFinalThird"},
		{"set-pieces", "PhaseAggregateSetPieces"},
		{"long-ball", "PhaseAggregateLongBall"},
		{"high-block", "PhaseAggregateHighBlock"},
		{"mid-block", "PhaseAggregateMidBlock"},
		{"low-block", "PhaseAggregateLowBlock"},
		{"high-press", "PhaseAggregateHighPress"},
		{"mid-press", "PhaseAggregateMidPress"},
		{"low-press", "PhaseAggregateLowPress"},
		{"counter-press", "PhaseAggregateCounterPress"},
		{"counterattack", "PhaseAggregateCounterattack"},
		{"attacking-transition", "PhaseAggregateAttackingTransition"},
		{"defensive-transition", "PhaseAggregateDefensiveTransition"},
		{"recovery", "PhaseAggregateRecovery"},
	}
)

type (
	// TeamStatMetric is one season team ranking built from the fdh-api
	// statistics: the public key of the route, the FIFA names that carry it, its
	// unit, whether the served value is averaged per match played (a total
	// over a running edition favours the teams that played more) and whether a
	// lower value is the better one (goals conceded). Group is the family of
	// the team profile the metric belongs to, empty for a ranking-only metric.
	TeamStatMetric struct {
		Key       string
		Group     string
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
// order: the groups of the team profile in the order they are shown, each with
// its metrics, then the ranking-only ones.
func TeamStatMetrics() []TeamStatMetric {
	metrics := []TeamStatMetric{
		{Key: "xg", Group: TeamStatGroupThreat, Names: []string{StatXG}, Unit: UnitCount, PerMatch: true},
		{Key: "threat", Group: TeamStatGroupThreat, Names: []string{StatThreat}, Unit: UnitScore, PerMatch: true},
		{Key: "pitch-control", Group: TeamStatGroupThreat, Names: []string{StatPitchControl}, Unit: UnitPercent},
		{Key: "possession", Group: TeamStatGroupThreat, Names: []string{StatPossession}, Unit: UnitPercent},
		{Key: "forced-turnovers", Group: TeamStatGroupThreat, Names: []string{StatForcedTurnovers}, Unit: UnitCount, PerMatch: true},
		{Key: "distance", Group: TeamStatGroupPhysical, Names: []string{StatTotalDistance}, Unit: UnitKilometers, PerMatch: true},
		{Key: "high-speed-running", Group: TeamStatGroupPhysical, Names: []string{StatHighSpeedRunning}, Unit: UnitKilometers, PerMatch: true},
		{Key: "high-speed-sprinting", Group: TeamStatGroupPhysical, Names: []string{StatHighSpeedSprinting}, Unit: UnitKilometers, PerMatch: true},
		{Key: "sprints", Group: TeamStatGroupPhysical, Names: []string{StatSprints}, Unit: UnitCount, PerMatch: true},
	}

	for _, l := range linebreakStats {
		metrics = append(metrics, TeamStatMetric{
			Key: "linebreaks-" + l.key, Group: TeamStatGroupLinebreaks, Names: []string{l.name}, Unit: UnitCount, PerMatch: true,
		})
	}

	for _, p := range phaseStats {
		metrics = append(metrics, TeamStatMetric{
			Key: "phase-" + p.key, Group: TeamStatGroupPhases, Names: []string{p.name}, Unit: UnitScore, PerMatch: true,
		})
	}

	return append(metrics, TeamStatMetric{
		Key: "goals-conceded", Names: []string{StatGoalsConceded}, Unit: UnitCount, PerMatch: true, Ascending: true,
	})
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
