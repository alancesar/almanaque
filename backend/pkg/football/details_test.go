package football

import "testing"

func TestSubstitutionReason_String(t *testing.T) {
	t.Parallel()

	tests := []struct {
		reason SubstitutionReason
		want   string
	}{
		{SubstitutionReasonUnknown, "Unknown"},
		{SubstitutionReasonInjury, "Injury"},
		{SubstitutionReasonTactical, "Tactical"},
		{SubstitutionReason(50), "Unknown"},
	}

	for _, tt := range tests {
		if got := tt.reason.String(); got != tt.want {
			t.Errorf("SubstitutionReason(%d).String() = %q, want %q", uint(tt.reason), got, tt.want)
		}
	}
}

func TestParseSubstitutionReason(t *testing.T) {
	t.Parallel()

	tests := []struct {
		s    string
		want SubstitutionReason
	}{
		{"Unknown", SubstitutionReasonUnknown},
		{"Injury", SubstitutionReasonInjury},
		{"Tactical", SubstitutionReasonTactical},
		{"garbage", SubstitutionReasonUnknown},
	}

	for _, tt := range tests {
		if got := ParseSubstitutionReason(tt.s); got != tt.want {
			t.Errorf("ParseSubstitutionReason(%q) = %d, want %d", tt.s, uint(got), uint(tt.want))
		}
	}
}

func TestSubstitutionReason_RoundTrip(t *testing.T) {
	t.Parallel()

	for _, r := range []SubstitutionReason{SubstitutionReasonInjury, SubstitutionReasonTactical} {
		if got := ParseSubstitutionReason(r.String()); got != r {
			t.Errorf("ParseSubstitutionReason(%q) = %d, want %d", r.String(), uint(got), uint(r))
		}
	}
}

func TestGoalType_String(t *testing.T) {
	t.Parallel()

	tests := []struct {
		goalType GoalType
		want     string
	}{
		{GoalTypeUnknown, "Unknown"},
		{GoalTypePenalty, "Penalty"},
		{GoalTypeGoal, "Goal"},
		{GoalTypeOwn, "Own"},
		{GoalTypeSecondPenalty, "SecondPenalty"},
		{GoalTypePsoGoal, "PsoGoal"},
		{GoalType(50), "Unknown"},
	}

	for _, tt := range tests {
		if got := tt.goalType.String(); got != tt.want {
			t.Errorf("GoalType(%d).String() = %q, want %q", uint(tt.goalType), got, tt.want)
		}
	}
}

func TestParseGoalType(t *testing.T) {
	t.Parallel()

	tests := []struct {
		s    string
		want GoalType
	}{
		{"Unknown", GoalTypeUnknown},
		{"Penalty", GoalTypePenalty},
		{"Goal", GoalTypeGoal},
		{"Own", GoalTypeOwn},
		{"SecondPenalty", GoalTypeSecondPenalty},
		{"PsoGoal", GoalTypePsoGoal},
		{"garbage", GoalTypeUnknown},
	}

	for _, tt := range tests {
		if got := ParseGoalType(tt.s); got != tt.want {
			t.Errorf("ParseGoalType(%q) = %d, want %d", tt.s, uint(got), uint(tt.want))
		}
	}
}

func TestGoalType_RoundTrip(t *testing.T) {
	t.Parallel()

	types := []GoalType{GoalTypePenalty, GoalTypeGoal, GoalTypeOwn, GoalTypeSecondPenalty, GoalTypePsoGoal}
	for _, gt := range types {
		if got := ParseGoalType(gt.String()); got != gt {
			t.Errorf("ParseGoalType(%q) = %d, want %d", gt.String(), uint(got), uint(gt))
		}
	}
}

func TestCardType_String(t *testing.T) {
	t.Parallel()

	tests := []struct {
		cardType CardType
		want     string
	}{
		{CardTypeUnknown, "Unknown"},
		{CardTypeYellow, "Yellow"},
		{CardTypeRed, "Red"},
		{CardTypeDoubleYellow, "DoubleYellow"},
		{CardTypeAll, "All"},
		{CardType(50), "Unknown"},
	}

	for _, tt := range tests {
		if got := tt.cardType.String(); got != tt.want {
			t.Errorf("CardType(%d).String() = %q, want %q", uint(tt.cardType), got, tt.want)
		}
	}
}

func TestParseCardType(t *testing.T) {
	t.Parallel()

	tests := []struct {
		s    string
		want CardType
	}{
		{"Unknown", CardTypeUnknown},
		{"Yellow", CardTypeYellow},
		{"Red", CardTypeRed},
		{"DoubleYellow", CardTypeDoubleYellow},
		{"All", CardTypeAll},
		{"garbage", CardTypeUnknown},
	}

	for _, tt := range tests {
		if got := ParseCardType(tt.s); got != tt.want {
			t.Errorf("ParseCardType(%q) = %d, want %d", tt.s, uint(got), uint(tt.want))
		}
	}
}

func TestCardType_RoundTrip(t *testing.T) {
	t.Parallel()

	types := []CardType{CardTypeYellow, CardTypeRed, CardTypeDoubleYellow, CardTypeAll}
	for _, ct := range types {
		if got := ParseCardType(ct.String()); got != ct {
			t.Errorf("ParseCardType(%q) = %d, want %d", ct.String(), uint(got), uint(ct))
		}
	}
}

func TestMatchPlayerStatus_String(t *testing.T) {
	t.Parallel()

	tests := []struct {
		status MatchPlayerStatus
		want   string
	}{
		{MatchPlayerStatusUnknown, "Unknown"},
		{MatchPlayerStatusStart, "Start"},
		{MatchPlayerStatusSub, "Sub"},
		{MatchPlayerStatus(50), "Unknown"},
	}

	for _, tt := range tests {
		if got := tt.status.String(); got != tt.want {
			t.Errorf("MatchPlayerStatus(%d).String() = %q, want %q", uint(tt.status), got, tt.want)
		}
	}
}

func TestParseMatchPlayerStatus(t *testing.T) {
	t.Parallel()

	tests := []struct {
		s    string
		want MatchPlayerStatus
	}{
		{"Unknown", MatchPlayerStatusUnknown},
		{"Start", MatchPlayerStatusStart},
		{"Sub", MatchPlayerStatusSub},
		{"garbage", MatchPlayerStatusUnknown},
	}

	for _, tt := range tests {
		if got := ParseMatchPlayerStatus(tt.s); got != tt.want {
			t.Errorf("ParseMatchPlayerStatus(%q) = %d, want %d", tt.s, uint(got), uint(tt.want))
		}
	}
}

func TestMatchPlayerStatus_RoundTrip(t *testing.T) {
	t.Parallel()

	for _, s := range []MatchPlayerStatus{MatchPlayerStatusStart, MatchPlayerStatusSub} {
		if got := ParseMatchPlayerStatus(s.String()); got != s {
			t.Errorf("ParseMatchPlayerStatus(%q) = %d, want %d", s.String(), uint(got), uint(s))
		}
	}
}

func TestPlayerFieldStatus_String(t *testing.T) {
	t.Parallel()

	tests := []struct {
		status PlayerFieldStatus
		want   string
	}{
		{PlayerFieldStatusUnknown, "Unknown"},
		{PlayerFieldStatusIn, "In"},
		{PlayerFieldStatusOut, "Out"},
		{PlayerFieldStatus(50), "Unknown"},
	}

	for _, tt := range tests {
		if got := tt.status.String(); got != tt.want {
			t.Errorf("PlayerFieldStatus(%d).String() = %q, want %q", uint(tt.status), got, tt.want)
		}
	}
}

func TestParsePlayerFieldStatus(t *testing.T) {
	t.Parallel()

	tests := []struct {
		s    string
		want PlayerFieldStatus
	}{
		{"Unknown", PlayerFieldStatusUnknown},
		{"In", PlayerFieldStatusIn},
		{"Out", PlayerFieldStatusOut},
		{"garbage", PlayerFieldStatusUnknown},
	}

	for _, tt := range tests {
		if got := ParsePlayerFieldStatus(tt.s); got != tt.want {
			t.Errorf("ParsePlayerFieldStatus(%q) = %d, want %d", tt.s, uint(got), uint(tt.want))
		}
	}
}

func TestPlayerFieldStatus_RoundTrip(t *testing.T) {
	t.Parallel()

	for _, s := range []PlayerFieldStatus{PlayerFieldStatusIn, PlayerFieldStatusOut} {
		if got := ParsePlayerFieldStatus(s.String()); got != s {
			t.Errorf("ParsePlayerFieldStatus(%q) = %d, want %d", s.String(), uint(got), uint(s))
		}
	}
}
