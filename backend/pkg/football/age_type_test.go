package football

import "testing"

func TestAgeType_String(t *testing.T) {
	t.Parallel()

	tests := []struct {
		ageType AgeType
		want    string
	}{
		{UnknownAgeType, "Unknown"},
		{Under17, "Under17"},
		{Under18, "Under18"},
		{Under19, "Under19"},
		{Under20, "Under20"},
		{Olympic, "Olympic"},
		{YouthOlympic, "YouthOlympic"},
		{Main, "Main"},
		{Under13, "Under13"},
		{Under14, "Under14"},
		{Under15, "Under15"},
		{Under16, "Under16"},
		{Under21, "Under21"},
		{Under22, "Under22"},
		{Under23, "Under23"},
		{AgeType(99), "Unknown"},
	}

	for _, tt := range tests {
		if got := tt.ageType.String(); got != tt.want {
			t.Errorf("AgeType(%d).String() = %q, want %q", uint(tt.ageType), got, tt.want)
		}
	}
}

func TestAgeType_IsKnown(t *testing.T) {
	t.Parallel()

	if UnknownAgeType.IsKnown() {
		t.Error("UnknownAgeType.IsKnown() = true, want false")
	}

	if AgeType(99).IsKnown() {
		t.Error("AgeType(99).IsKnown() = true, want false")
	}

	for _, at := range []AgeType{
		Under17, Under18, Under19, Under20, Olympic, YouthOlympic, Main,
		Under13, Under14, Under15, Under16, Under21, Under22, Under23,
	} {
		if !at.IsKnown() {
			t.Errorf("AgeType(%d).IsKnown() = false, want true", uint(at))
		}
	}
}

func TestParseAgeType(t *testing.T) {
	t.Parallel()

	tests := []struct {
		s    string
		want AgeType
	}{
		{"Main", Main},
		{"Under20", Under20},
		{"Under17", Under17},
		{"Olympic", Olympic},
		{"Unknown", UnknownAgeType},
		{"", UnknownAgeType},
		{"garbage", UnknownAgeType},
	}

	for _, tt := range tests {
		if got := ParseAgeType(tt.s); got != tt.want {
			t.Errorf("ParseAgeType(%q) = %d, want %d", tt.s, uint(got), uint(tt.want))
		}
	}
}

func TestAgeType_RoundTrip(t *testing.T) {
	t.Parallel()

	for _, at := range []AgeType{
		Under17, Under18, Under19, Under20, Olympic, YouthOlympic, Main,
		Under13, Under14, Under15, Under16, Under21, Under22, Under23,
	} {
		if got := ParseAgeType(at.String()); got != at {
			t.Errorf("ParseAgeType(%q) = %d, want %d", at.String(), uint(got), uint(at))
		}
	}
}
