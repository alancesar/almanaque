package football

import "testing"

func TestGender_String(t *testing.T) {
	t.Parallel()

	tests := []struct {
		gender Gender
		want   string
	}{
		{Male, "Male"},
		{Female, "Female"},
		{UnknownGender, "Unknown"},
		{Gender(0), "Unknown"},
	}

	for _, tt := range tests {
		if got := tt.gender.String(); got != tt.want {
			t.Errorf("Gender(%d).String() = %q, want %q", uint(tt.gender), got, tt.want)
		}
	}
}

func TestParseGender(t *testing.T) {
	t.Parallel()

	tests := []struct {
		s    string
		want Gender
	}{
		{"Male", Male},
		{"Female", Female},
		{"Unknown", UnknownGender},
		{"garbage", UnknownGender},
	}

	for _, tt := range tests {
		if got := ParseGender(tt.s); got != tt.want {
			t.Errorf("ParseGender(%q) = %d, want %d", tt.s, uint(got), uint(tt.want))
		}
	}
}

func TestGender_RoundTrip(t *testing.T) {
	t.Parallel()

	for _, g := range []Gender{Male, Female} {
		if got := ParseGender(g.String()); got != g {
			t.Errorf("ParseGender(%q) = %d, want %d", g.String(), uint(got), uint(g))
		}
	}
}
