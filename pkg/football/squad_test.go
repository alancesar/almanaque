package football

import "testing"

func TestPlayerPosition_String(t *testing.T) {
	t.Parallel()

	tests := []struct {
		position PlayerPosition
		want     string
	}{
		{Goalkeeper, "Goalkeeper"},
		{Defender, "Defender"},
		{Midfielder, "Midfielder"},
		{Forward, "Forward"},
		// UnknownPosition has no case of its own; it falls through to the
		// same "Unknown" default as any unrecognized value.
		{UnknownPosition, "Unknown"},
		{Wing, "Wing"},
		{Pivot, "Pivot"},
		{VAR, "VAR"},
		{Substitute, "Substitute"},
		{PlayerPosition(50), "Unknown"},
	}

	for _, tt := range tests {
		if got := tt.position.String(); got != tt.want {
			t.Errorf("PlayerPosition(%d).String() = %q, want %q", uint(tt.position), got, tt.want)
		}
	}
}

func TestParsePlayerPosition(t *testing.T) {
	t.Parallel()

	tests := []struct {
		s    string
		want PlayerPosition
	}{
		{"Goalkeeper", Goalkeeper},
		{"Defender", Defender},
		{"Midfielder", Midfielder},
		{"Forward", Forward},
		{"Wing", Wing},
		{"Pivot", Pivot},
		{"VAR", VAR},
		{"Substitute", Substitute},
		{"garbage", UnknownPosition},
	}

	for _, tt := range tests {
		if got := ParsePlayerPosition(tt.s); got != tt.want {
			t.Errorf("ParsePlayerPosition(%q) = %d, want %d", tt.s, uint(got), uint(tt.want))
		}
	}
}

func TestPlayerPosition_RoundTrip(t *testing.T) {
	t.Parallel()

	positions := []PlayerPosition{
		Goalkeeper, Defender, Midfielder, Forward, Wing, Pivot, VAR, Substitute,
	}

	for _, p := range positions {
		if got := ParsePlayerPosition(p.String()); got != p {
			t.Errorf("ParsePlayerPosition(%q) = %d, want %d", p.String(), uint(got), uint(p))
		}
	}
}
