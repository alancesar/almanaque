package football

import "testing"

func TestOfficialType_String(t *testing.T) {
	t.Parallel()

	tests := []struct {
		officialType OfficialType
		want         string
	}{
		{OfficialTypeUnknown, "Unknown"},
		{OfficialTypeMain, "Main"},
		{OfficialTypeLineman1, "Lineman1"},
		{OfficialTypeLineman2, "Lineman2"},
		{OfficialTypeFourthOfficial, "FourthOfficial"},
		{OfficialTypeVideoAssistantReferee, "VideoAssistantReferee"},
		{OfficialTypeReserveReferee, "ReserveReferee"},
		{OfficialTypeOffsideVideoAssistantReferee, "OffsideVideoAssistantReferee"},
		{OfficialTypeAssistantVideoAssistantReferee, "AssistantVideoAssistantReferee"},
		{OfficialTypeSupportVideoAssistantReferee, "SupportVideoAssistantReferee"},
		{OfficialTypeReserveAssistantReferee, "ReserveAssistantReferee"},
		{OfficialTypeSecondReferee, "SecondReferee"},
		{OfficialTypeThirdReferee, "ThirdReferee"},
		{OfficialTypeTimekeeper, "Timekeeper"},
		{OfficialType(50), "Unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			t.Parallel()

			if got := tt.officialType.String(); got != tt.want {
				t.Errorf("OfficialType(%d).String() = %q, want %q", tt.officialType, got, tt.want)
			}

			if tt.officialType != OfficialType(50) && ParseOfficialType(tt.want) != tt.officialType {
				t.Errorf("ParseOfficialType(%q) = %d, want %d", tt.want, ParseOfficialType(tt.want), tt.officialType)
			}
		})
	}
}

// OfficialType and RefereeRole share numbers with different meanings; this
// pins the one the issue called out so the two are never merged.
func TestOfficialType_DiffersFromRefereeRole(t *testing.T) {
	t.Parallel()

	if got := OfficialType(4).String(); got != "FourthOfficial" {
		t.Errorf("OfficialType(4) = %q, want FourthOfficial", got)
	}

	if got := RefereeRole(4).String(); got != "ReserveReferee" {
		t.Errorf("RefereeRole(4) = %q, want ReserveReferee", got)
	}
}
