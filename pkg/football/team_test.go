package football

import "testing"

func TestTeamType_String(t *testing.T) {
	t.Parallel()

	tests := []struct {
		teamType TeamType
		want     string
	}{
		{Club, "Club"},
		{National, "National"},
		{Other, "Other"},
		{UnknownTeamType, "Unknown"},
		{TeamType(50), "Unknown"},
	}

	for _, tt := range tests {
		if got := tt.teamType.String(); got != tt.want {
			t.Errorf("TeamType(%d).String() = %q, want %q", uint(tt.teamType), got, tt.want)
		}
	}
}

func TestParseTeamType(t *testing.T) {
	t.Parallel()

	tests := []struct {
		s    string
		want TeamType
	}{
		{"Club", Club},
		{"National", National},
		{"Other", Other},
		{"garbage", UnknownTeamType},
	}

	for _, tt := range tests {
		if got := ParseTeamType(tt.s); got != tt.want {
			t.Errorf("ParseTeamType(%q) = %d, want %d", tt.s, uint(got), uint(tt.want))
		}
	}
}

func TestTeamType_RoundTrip(t *testing.T) {
	t.Parallel()

	for _, tt := range []TeamType{Club, National, Other} {
		if got := ParseTeamType(tt.String()); got != tt {
			t.Errorf("ParseTeamType(%q) = %d, want %d", tt.String(), uint(got), uint(tt))
		}
	}
}
