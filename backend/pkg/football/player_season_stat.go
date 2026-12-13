package football

// Names of the fdh-api season metrics the player endpoints read. FIFA's set of
// names differs by edition, so each ranking lists the names that carry it.
const (
	StatGoals                = "Goals"
	StatAssists              = "Assists"
	StatXG                   = "XG"
	StatTimePlayed           = "TimePlayed"
	StatMatchesPlayed        = "MatchesPlayed"
	StatTopSpeed             = "TopSpeed"
	StatTotalDistance        = "TotalDistance"
	StatDefensivePressures   = "DefensivePressuresApplied"
	StatGoalkeeperSaves      = "GoalkeeperSaves"
	StatGoalkeeperSavesShort = "GKSaves"
	StatCleanSheets          = "CleanSheets"
	StatAttempts             = "AttemptAtGoal"
	StatAttemptsOnTarget     = "AttemptAtGoalOnTarget"
	StatPasses               = "Passes"
	StatPassesCompleted      = "PassesCompleted"

	// metersPerKilometer converts FIFA's TotalDistance (meters) to kilometers.
	metersPerKilometer = 1000
	// minutesPer90 is the length of a match the per-90 values are scaled to.
	minutesPer90 = 90
	// MinMinutesForPer90Ranking keeps a substitute who played five minutes
	// from topping a per-90 ranking.
	MinMinutesForPer90Ranking = 90

	// Units a StatMetric is reported in.
	UnitCount          = "count"
	UnitKilometers     = "km"
	UnitKilometersHour = "km/h"
)

type (
	// StatMetric is one season player ranking built from the fdh-api statistics:
	// the public key of the route, the FIFA names that carry it (the first one
	// FIFA sent for a player wins, so list them by preference), its unit and
	// whether it adds up over matches, which is what makes a per-90 value
	// meaningful (a top speed or a rate does not).
	StatMetric struct {
		Key      string
		Names    []string
		Unit     string
		Counting bool
	}

	// PlayerSeasonStatistics is a player's statistics in one edition. Per90
	// holds the counting metrics scaled to 90 minutes, empty when the player
	// has no minutes on record.
	PlayerSeasonStatistics struct {
		SeasonID      uint        `json:"season_id"`
		CompetitionID uint        `json:"competition_id"`
		Year          uint        `json:"year"`
		Team          Team        `json:"team"`
		MatchesPlayed uint        `json:"matches_played"`
		MinutesPlayed float64     `json:"minutes_played"`
		Statistics    []Statistic `json:"statistics"`
		Per90         []Statistic `json:"per_90"`
	}

	// PlayerStatRankingEntry is one line of a season ranking built from a
	// StatMetric.
	PlayerStatRankingEntry struct {
		Rank          uint    `json:"rank"`
		Player        Player  `json:"player"`
		Team          Team    `json:"team"`
		MatchesPlayed uint    `json:"matches_played"`
		MinutesPlayed float64 `json:"minutes_played"`
		Value         float64 `json:"value"`
		// Per90 is nil for a metric that is not counting, and for a player
		// under MinMinutesForPer90Ranking.
		Per90 *float64 `json:"per_90,omitempty"`
	}

	// PlayerStatRanking is a season ranking with the metric it ranks, so the
	// caller knows the unit.
	PlayerStatRanking struct {
		Metric  string                   `json:"metric"`
		Unit    string                   `json:"unit"`
		Entries []PlayerStatRankingEntry `json:"entries"`
	}
)

// FromFIFA converts a value as FIFA sends it to the metric's unit: only the
// distance changes, from meters to kilometers.
func (m StatMetric) FromFIFA(value float64) float64 {
	if m.Unit == UnitKilometers {
		return value / metersPerKilometer
	}

	return value
}

// StatMetrics returns every season ranking the API serves, in display order.
func StatMetrics() []StatMetric {
	return []StatMetric{
		{Key: "xg", Names: []string{StatXG}, Unit: UnitCount, Counting: true},
		{Key: "pressures", Names: []string{StatDefensivePressures}, Unit: UnitCount, Counting: true},
		{Key: "saves", Names: []string{StatGoalkeeperSaves, StatGoalkeeperSavesShort}, Unit: UnitCount, Counting: true},
		{Key: "clean-sheets", Names: []string{StatCleanSheets}, Unit: UnitCount, Counting: true},
		{Key: "top-speed", Names: []string{StatTopSpeed}, Unit: UnitKilometersHour},
		{Key: "distance", Names: []string{StatTotalDistance}, Unit: UnitKilometers, Counting: true},
	}
}

// ParseStatMetric returns the ranking served under key, and false for a key
// the API does not know.
func ParseStatMetric(key string) (StatMetric, bool) {
	for _, m := range StatMetrics() {
		if m.Key == key {
			return m, true
		}
	}

	return StatMetric{}, false
}

// Per90Statistics scales the counting metrics of a player to 90 minutes. It
// returns nil when minutes is not positive. Goals, assists, shots and passes are
// included besides the ranked metrics: the caller decides which ones to show.
func Per90Statistics(stats []Statistic, minutes float64) []Statistic {
	if minutes <= 0 {
		return nil
	}

	counting := make(map[string]struct{})

	for _, m := range StatMetrics() {
		if m.Counting {
			for _, name := range m.Names {
				counting[name] = struct{}{}
			}
		}
	}

	counting[StatGoals] = struct{}{}
	counting[StatAssists] = struct{}{}
	counting[StatAttempts] = struct{}{}
	counting[StatAttemptsOnTarget] = struct{}{}
	counting[StatPasses] = struct{}{}
	counting[StatPassesCompleted] = struct{}{}

	per90 := make([]Statistic, 0, len(counting))

	for _, s := range stats {
		if _, ok := counting[s.Name]; ok {
			per90 = append(per90, Statistic{Name: s.Name, Value: s.Value / minutes * minutesPer90})
		}
	}

	return per90
}
