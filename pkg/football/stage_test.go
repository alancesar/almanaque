package football

import "testing"

func TestStageType_String(t *testing.T) {
	t.Parallel()

	tests := []struct {
		stageType StageType
		want      string
	}{
		{Knockout, "Knockout"},
		{GroupStage, "GroupStage"},
		{League, "League"},
		{UnknownStageType, "Unknown"},
		{StageType(50), "Unknown"},
	}

	for _, tt := range tests {
		if got := tt.stageType.String(); got != tt.want {
			t.Errorf("StageType(%d).String() = %q, want %q", uint(tt.stageType), got, tt.want)
		}
	}
}

func TestParseStageType(t *testing.T) {
	t.Parallel()

	tests := []struct {
		s    string
		want StageType
	}{
		{"Knockout", Knockout},
		{"GroupStage", GroupStage},
		{"League", League},
		{"garbage", UnknownStageType},
	}

	for _, tt := range tests {
		if got := ParseStageType(tt.s); got != tt.want {
			t.Errorf("ParseStageType(%q) = %d, want %d", tt.s, uint(got), uint(tt.want))
		}
	}
}

func TestStageType_RoundTrip(t *testing.T) {
	t.Parallel()

	for _, st := range []StageType{Knockout, GroupStage, League} {
		if got := ParseStageType(st.String()); got != st {
			t.Errorf("ParseStageType(%q) = %d, want %d", st.String(), uint(got), uint(st))
		}
	}
}
