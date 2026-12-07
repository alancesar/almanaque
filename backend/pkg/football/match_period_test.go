package football

import "testing"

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
