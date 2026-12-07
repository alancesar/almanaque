package football

import "testing"

// Most MatchStatus/ResultType values can't be sampled from a real payload — a
// World Cup produces Played/ToBePlayed and ResultType 0-3, and nothing else —
// so the mapping is pinned here instead. See docs/match-open-questions.md.

func TestMatchStatus_String(t *testing.T) {
	t.Parallel()

	tests := []struct {
		status MatchStatus
		want   string
	}{
		{MatchStatusPlayed, "Played"},
		{MatchStatusToBePlayed, "ToBePlayed"},
		{MatchStatusLive, "Live"},
		{MatchStatusAbandoned, "Abandoned"},
		{MatchStatusPostponed, "Postponed"},
		{MatchStatusCancelled, "Cancelled"},
		{MatchStatusForfeited, "Forfeited"},
		{MatchStatusDelayed, "Delayed"},
		{MatchStatusInterruption, "Interruption"},
		{MatchStatusLineUps, "LineUps"},
		{MatchStatusRescheduled, "Rescheduled"},
		{MatchStatusSuspended, "Suspended"},
		// 2, 5 and 6 are unassigned in FIFA's numbering.
		{MatchStatus(2), "Unknown"},
		{MatchStatus(6), "Unknown"},
		{MatchStatus(50), "Unknown"},
	}

	for _, tt := range tests {
		if got := tt.status.String(); got != tt.want {
			t.Errorf("MatchStatus(%d).String() = %q, want %q", uint(tt.status), got, tt.want)
		}
	}
}

func TestResultType_String(t *testing.T) {
	t.Parallel()

	tests := []struct {
		result ResultType
		want   string
	}{
		// FIFA spells 0 "Unknow"; it stringifies through the default branch.
		{ResultTypeUnknown, "Unknown"},
		{ResultTypeNormalResult, "NormalResult"},
		{ResultTypePenaltyShootout, "PenaltyShootout"},
		{ResultTypeExtraTime, "ExtraTime"},
		{ResultTypeAggregated, "Aggregated"},
		{ResultTypeAggregatedExtraTime, "AggregatedExtraTime"},
		{ResultTypeAwayGoal, "AwayGoal"},
		{ResultTypeAwayGoalExtraTime, "AwayGoalExtraTime"},
		{ResultTypeGoldenGoal, "GoldenGoal"},
		{ResultTypeSilverGoal, "SilverGoal"},
		{ResultTypeTossOfCoin, "TossOfCoin"},
		{ResultTypeForfeit, "Forfeit"},
		{ResultTypeAwarded, "Awarded"},
		{ResultType(13), "Unknown"},
	}

	for _, tt := range tests {
		if got := tt.result.String(); got != tt.want {
			t.Errorf("ResultType(%d).String() = %q, want %q", uint(tt.result), got, tt.want)
		}
	}
}

func TestParseMatchStatus(t *testing.T) {
	t.Parallel()

	tests := []struct {
		s    string
		want MatchStatus
	}{
		{"Played", MatchStatusPlayed},
		{"ToBePlayed", MatchStatusToBePlayed},
		{"Live", MatchStatusLive},
		{"Abandoned", MatchStatusAbandoned},
		{"Postponed", MatchStatusPostponed},
		{"Cancelled", MatchStatusCancelled},
		{"Forfeited", MatchStatusForfeited},
		{"Delayed", MatchStatusDelayed},
		{"Interruption", MatchStatusInterruption},
		{"LineUps", MatchStatusLineUps},
		{"Rescheduled", MatchStatusRescheduled},
		{"Suspended", MatchStatusSuspended},
		// An unrecognized string (e.g. a future FIFA value not yet mapped)
		// must not resolve to MatchStatusPlayed — its zero value is real.
		{"garbage", MatchStatusUnknown},
	}

	for _, tt := range tests {
		if got := ParseMatchStatus(tt.s); got != tt.want {
			t.Errorf("ParseMatchStatus(%q) = %d, want %d", tt.s, uint(got), uint(tt.want))
		}
	}
}

func TestMatchStatus_RoundTrip(t *testing.T) {
	t.Parallel()

	statuses := []MatchStatus{
		MatchStatusPlayed, MatchStatusToBePlayed, MatchStatusLive,
		MatchStatusAbandoned, MatchStatusPostponed, MatchStatusCancelled,
		MatchStatusForfeited, MatchStatusDelayed, MatchStatusInterruption,
		MatchStatusLineUps, MatchStatusRescheduled, MatchStatusSuspended,
	}

	for _, s := range statuses {
		if got := ParseMatchStatus(s.String()); got != s {
			t.Errorf("ParseMatchStatus(%q) = %d, want %d", s.String(), uint(got), uint(s))
		}
	}
}

func TestParseResultType(t *testing.T) {
	t.Parallel()

	tests := []struct {
		s    string
		want ResultType
	}{
		{"Unknown", ResultTypeUnknown},
		{"NormalResult", ResultTypeNormalResult},
		{"PenaltyShootout", ResultTypePenaltyShootout},
		{"ExtraTime", ResultTypeExtraTime},
		{"Aggregated", ResultTypeAggregated},
		{"AggregatedExtraTime", ResultTypeAggregatedExtraTime},
		{"AwayGoal", ResultTypeAwayGoal},
		{"AwayGoalExtraTime", ResultTypeAwayGoalExtraTime},
		{"GoldenGoal", ResultTypeGoldenGoal},
		{"SilverGoal", ResultTypeSilverGoal},
		{"TossOfCoin", ResultTypeTossOfCoin},
		{"Forfeit", ResultTypeForfeit},
		{"Awarded", ResultTypeAwarded},
		{"garbage", ResultTypeUnknown},
	}

	for _, tt := range tests {
		if got := ParseResultType(tt.s); got != tt.want {
			t.Errorf("ParseResultType(%q) = %d, want %d", tt.s, uint(got), uint(tt.want))
		}
	}
}

func TestResultType_RoundTrip(t *testing.T) {
	t.Parallel()

	results := []ResultType{
		ResultTypeNormalResult, ResultTypePenaltyShootout, ResultTypeExtraTime,
		ResultTypeAggregated, ResultTypeAggregatedExtraTime, ResultTypeAwayGoal,
		ResultTypeAwayGoalExtraTime, ResultTypeGoldenGoal, ResultTypeSilverGoal,
		ResultTypeTossOfCoin, ResultTypeForfeit, ResultTypeAwarded,
	}

	for _, r := range results {
		if got := ParseResultType(r.String()); got != r {
			t.Errorf("ParseResultType(%q) = %d, want %d", r.String(), uint(got), uint(r))
		}
	}
}
