package football

import "testing"

func TestRefereeRole_String(t *testing.T) {
	t.Parallel()

	tests := []struct {
		role RefereeRole
		want string
	}{
		{UnknownRole, "Unknown"},
		// MainReferee stringifies to "Referee", keeping FIFA's own name.
		{MainReferee, "Referee"},
		{AssistantReferee, "AssistantReferee"},
		{VideoAssistantReferee, "VideoAssistantReferee"},
		{ReserveReferee, "ReserveReferee"},
		{AssistantVideoAssistantReferee, "AssistantVideoAssistantReferee"},
		{OffsideVideoAssistantReferee, "OffsideVideoAssistantReferee"},
		{SupportVideoAssistantReferee, "SupportVideoAssistantReferee"},
		{BeachSoccerReferee, "BeachSoccerReferee"},
		{SecondReferee, "SecondReferee"},
		{ThirdReferee, "ThirdReferee"},
		{Timekeeper, "Timekeeper"},
		{FutsalReferee, "FutsalReferee"},
		{FutsalWomenReferee, "FutsalWomenReferee"},
		{WomenReferee, "WomenReferee"},
		{WomenAssistantReferee, "WomenAssistantReferee"},
		{VideoMatchOfficial, "VideoMatchOfficial"},
		{RefereeRole(50), "Unknown"},
	}

	for _, tt := range tests {
		if got := tt.role.String(); got != tt.want {
			t.Errorf("RefereeRole(%d).String() = %q, want %q", uint(tt.role), got, tt.want)
		}
	}
}

func TestParseRefereeRole(t *testing.T) {
	t.Parallel()

	tests := []struct {
		s    string
		want RefereeRole
	}{
		{"Unknown", UnknownRole},
		// "Referee" (not "MainReferee") must parse back to MainReferee.
		{"Referee", MainReferee},
		{"AssistantReferee", AssistantReferee},
		{"VideoAssistantReferee", VideoAssistantReferee},
		{"ReserveReferee", ReserveReferee},
		{"AssistantVideoAssistantReferee", AssistantVideoAssistantReferee},
		{"OffsideVideoAssistantReferee", OffsideVideoAssistantReferee},
		{"SupportVideoAssistantReferee", SupportVideoAssistantReferee},
		{"BeachSoccerReferee", BeachSoccerReferee},
		{"SecondReferee", SecondReferee},
		{"ThirdReferee", ThirdReferee},
		{"Timekeeper", Timekeeper},
		{"FutsalReferee", FutsalReferee},
		{"FutsalWomenReferee", FutsalWomenReferee},
		{"WomenReferee", WomenReferee},
		{"WomenAssistantReferee", WomenAssistantReferee},
		{"VideoMatchOfficial", VideoMatchOfficial},
		{"garbage", UnknownRole},
	}

	for _, tt := range tests {
		if got := ParseRefereeRole(tt.s); got != tt.want {
			t.Errorf("ParseRefereeRole(%q) = %d, want %d", tt.s, uint(got), uint(tt.want))
		}
	}
}

func TestRefereeRole_RoundTrip(t *testing.T) {
	t.Parallel()

	roles := []RefereeRole{
		MainReferee, AssistantReferee, VideoAssistantReferee, ReserveReferee,
		AssistantVideoAssistantReferee, OffsideVideoAssistantReferee,
		SupportVideoAssistantReferee, BeachSoccerReferee, SecondReferee,
		ThirdReferee, Timekeeper, FutsalReferee, FutsalWomenReferee,
		WomenReferee, WomenAssistantReferee, VideoMatchOfficial,
	}

	for _, r := range roles {
		if got := ParseRefereeRole(r.String()); got != r {
			t.Errorf("ParseRefereeRole(%q) = %d, want %d", r.String(), uint(got), uint(r))
		}
	}
}
