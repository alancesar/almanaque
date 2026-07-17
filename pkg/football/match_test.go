package football

import "testing"

// Most MatchStatus/ResultType values can't be sampled from a real payload — a
// World Cup produces Played/ToBePlayed and ResultType 0-3, and nothing else —
// so the mapping is pinned here instead. See docs/match-open-questions.md.

func TestMatchStatus_String(t *testing.T) {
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
