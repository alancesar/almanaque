package football

import "testing"

var (
	// allEventTypes lists every defined EventType constant, in the same order as
	// eventTypeNames. Used to check ParseEventType against
	// String() for every value the package knows about, rather than a handful
	// of samples — EventType has 90 constants and gaps in its numbering (73-74
	// are unassigned between FoulCausingPenalty and RefereeSubstitution).
	allEventTypes = []EventType{
		Goal, Assist, YellowCard, RedCard, Red2Yellow, Substitution, Penalty,
		StartTime, EndTime, PauseTime, ResumeTime, Suspension, Shot, BigChance,
		FreeKick, Offside, Corner, Save, Foul, TossCoin, Dribbling, Skill,
		Tackle, DroppedBall, ThrowIn, Clearance, EndMatch, AerialDuel, BallOut,
		Punch, Claim, TimeOut, HitBar, HitPost, OwnGoal, PenaltyShootOut,
		SecondPenalty, HandBall, Simulation, GoalFromFreeKick,
		GoalFromIndirectKick, GoalFromPenalty, GoalFromSecondPenalty,
		GoalOverhead, HitBarFromFreeKick, HitBarFromIndirectKick,
		HitBarFromPenalty, HitBarFromSecondPenalty, HitBarOverhead,
		HitPostFromFreeKick, HitPostFromIndirectKick, HitPostFromPenalty,
		HitPostFromSecondPenalty, HitPostOverhead, ShotFromIndirectKick,
		ShotFromPenalty, ShotOverhead, SaveByGoalKeeper, SaveFromFreeKick,
		SaveFromIndirectKick, SaveFromPenalty, SaveFromSecondPenalty,
		SaveOverhead, BallOutFromFreeKick, BallOutFromIndirectKick,
		BallOutFromPenalty, BallOutFromSecondPenalty, BallOutOverhead,
		EndTimeWithExtra, EndTimeWithPSO, StartMatch, VarNotification,
		FoulCausingPenalty, RefereeSubstitution, VideoSupport, Delay, Resume,
		TossCoinBall, TossCoinSide, TossCoinFirst, TossCoinSecond,
		DelayByCooling, DelayByFuelling, DelayByWeather, DelayByMedical,
		DelayBySupport, Card, PlayerOn, PlayerOff, Miss, AttemptSaved,
		PlayerChangedJerseyNumber, TempGoal, TempAttempt, Postponed,
		RescindedCard, TempSave, ResumedAfterAbandon, InjuryTimeAnnouncement,
		DelayedStart, EarlyEnd, DeletedAfterReview, CoachSetup,
	}
)

func TestMatchPeriod_String(t *testing.T) {
	t.Parallel()

	tests := []struct {
		period MatchPeriod
		want   string
	}{
		{UnknownPeriod, "Unknown"},
		{Scheduled, "Scheduled"},
		{PreMatch, "PreMatch"},
		{FirstHalf, "FirstHalf"},
		{HalfTime, "HalfTime"},
		{SecondHalf, "SecondHalf"},
		{ExtraTime, "ExtraTime"},
		{ExtraFirstHalf, "ExtraFirstHalf"},
		{ExtraHalfTime, "ExtraHalfTime"},
		{ExtraSecondHalf, "ExtraSecondHalf"},
		{FullTime, "FullTime"},
		{PenaltyShootout, "PenaltyShootout"},
		{PostMatch, "PostMatch"},
		{Abandoned, "Abandoned"},
		{ThirdHalf, "ThirdHalf"},
		{BreakSecondHalf, "BreakSecondHalf"},
		{PrePenaltyShootout, "PrePenaltyShootout"},
		{PreExtraTime, "PreExtraTime"},
		{MatchPeriod(50), "Unknown"},
	}

	for _, tt := range tests {
		if got := tt.period.String(); got != tt.want {
			t.Errorf("MatchPeriod(%d).String() = %q, want %q", uint(tt.period), got, tt.want)
		}
	}
}

func TestParseMatchPeriod(t *testing.T) {
	t.Parallel()

	tests := []struct {
		s    string
		want MatchPeriod
	}{
		{"Unknown", UnknownPeriod},
		{"Scheduled", Scheduled},
		{"PreMatch", PreMatch},
		{"FirstHalf", FirstHalf},
		{"HalfTime", HalfTime},
		{"SecondHalf", SecondHalf},
		{"ExtraTime", ExtraTime},
		{"ExtraFirstHalf", ExtraFirstHalf},
		{"ExtraHalfTime", ExtraHalfTime},
		{"ExtraSecondHalf", ExtraSecondHalf},
		{"FullTime", FullTime},
		{"PenaltyShootout", PenaltyShootout},
		{"PostMatch", PostMatch},
		{"Abandoned", Abandoned},
		{"ThirdHalf", ThirdHalf},
		{"BreakSecondHalf", BreakSecondHalf},
		{"PrePenaltyShootout", PrePenaltyShootout},
		{"PreExtraTime", PreExtraTime},
		{"garbage", UnknownPeriod},
	}

	for _, tt := range tests {
		if got := ParseMatchPeriod(tt.s); got != tt.want {
			t.Errorf("ParseMatchPeriod(%q) = %d, want %d", tt.s, uint(got), uint(tt.want))
		}
	}
}

func TestMatchPeriod_RoundTrip(t *testing.T) {
	t.Parallel()

	periods := []MatchPeriod{
		Scheduled, PreMatch, FirstHalf, HalfTime, SecondHalf, ExtraTime,
		ExtraFirstHalf, ExtraHalfTime, ExtraSecondHalf, FullTime,
		PenaltyShootout, PostMatch, Abandoned, ThirdHalf, BreakSecondHalf,
		PrePenaltyShootout, PreExtraTime,
	}

	for _, p := range periods {
		if got := ParseMatchPeriod(p.String()); got != p {
			t.Errorf("ParseMatchPeriod(%q) = %d, want %d", p.String(), uint(got), uint(p))
		}
	}
}

func TestEventType_String(t *testing.T) {
	t.Parallel()

	for _, e := range allEventTypes {
		if got := e.String(); got == "Unknown" {
			t.Errorf("EventType(%d).String() = %q, want a named value", uint(e), got)
		}
	}

	// Gaps in FIFA's numbering (73, 74) fall through to the default branch.
	tests := []EventType{EventType(73), EventType(74), EventType(500)}
	for _, e := range tests {
		if got := e.String(); got != "Unknown" {
			t.Errorf("EventType(%d).String() = %q, want %q", uint(e), got, "Unknown")
		}
	}
}

func TestParseEventType(t *testing.T) {
	t.Parallel()

	if got := ParseEventType("Goal"); got != Goal {
		t.Errorf("ParseEventType(%q) = %d, want %d", "Goal", uint(got), uint(Goal))
	}

	if got := ParseEventType("garbage"); got != UnknownEventType {
		t.Errorf("ParseEventType(%q) = %d, want %d", "garbage", uint(got), uint(UnknownEventType))
	}
}

func TestEventType_RoundTrip(t *testing.T) {
	t.Parallel()

	for _, e := range allEventTypes {
		if got := ParseEventType(e.String()); got != e {
			t.Errorf("ParseEventType(%q) = %d, want %d", e.String(), uint(got), uint(e))
		}
	}
}
