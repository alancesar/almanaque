package football

import "testing"

func TestPenaltyOutcome_String(t *testing.T) {
	t.Parallel()

	tests := []struct {
		outcome PenaltyOutcome
		want    string
	}{
		{PenaltyOutcomeUnknown, "Unknown"},
		{PenaltyOutcomeScored, "Scored"},
		{PenaltyOutcomeHitBar, "HitBar"},
		{PenaltyOutcomeHitPost, "HitPost"},
		{PenaltyOutcomeSaved, "Saved"},
		{PenaltyOutcomeOffTarget, "OffTarget"},
		{PenaltyOutcome(6), "Unknown"},
	}

	for _, tt := range tests {
		if got := tt.outcome.String(); got != tt.want {
			t.Errorf("PenaltyOutcome(%d).String() = %q, want %q", uint(tt.outcome), got, tt.want)
		}
	}
}

func TestParsePenaltyOutcome(t *testing.T) {
	t.Parallel()

	for _, want := range []PenaltyOutcome{
		PenaltyOutcomeUnknown,
		PenaltyOutcomeScored,
		PenaltyOutcomeHitBar,
		PenaltyOutcomeHitPost,
		PenaltyOutcomeSaved,
		PenaltyOutcomeOffTarget,
	} {
		if got := ParsePenaltyOutcome(want.String()); got != want {
			t.Errorf("ParsePenaltyOutcome(%q) = %d, want %d", want.String(), uint(got), uint(want))
		}
	}

	if got := ParsePenaltyOutcome("garbage"); got != PenaltyOutcomeUnknown {
		t.Errorf("ParsePenaltyOutcome(\"garbage\") = %d, want 0", uint(got))
	}
}
