package football

import (
	"time"
)

// RefereeRole values. Numbering and names follow FIFA's swagger spec
// exactly (docs/swagger_v1.json, Referee.Role), which covers officials for
// futsal and beach soccer alongside the football ones.
const (
	UnknownRole                    RefereeRole = 0
	MainReferee                    RefereeRole = 1
	AssistantReferee               RefereeRole = 2
	VideoAssistantReferee          RefereeRole = 3
	ReserveReferee                 RefereeRole = 4
	AssistantVideoAssistantReferee RefereeRole = 5
	OffsideVideoAssistantReferee   RefereeRole = 6
	SupportVideoAssistantReferee   RefereeRole = 7
	BeachSoccerReferee             RefereeRole = 8
	SecondReferee                  RefereeRole = 9
	ThirdReferee                   RefereeRole = 10
	Timekeeper                     RefereeRole = 11
	FutsalReferee                  RefereeRole = 12
	FutsalWomenReferee             RefereeRole = 13
	WomenReferee                   RefereeRole = 14
	WomenAssistantReferee          RefereeRole = 15
	VideoMatchOfficial             RefereeRole = 16
)

var (
	refereeRoleNames = map[RefereeRole]string{
		MainReferee:                    "Referee",
		AssistantReferee:               "AssistantReferee",
		VideoAssistantReferee:          "VideoAssistantReferee",
		ReserveReferee:                 "ReserveReferee",
		AssistantVideoAssistantReferee: "AssistantVideoAssistantReferee",
		OffsideVideoAssistantReferee:   "OffsideVideoAssistantReferee",
		SupportVideoAssistantReferee:   "SupportVideoAssistantReferee",
		BeachSoccerReferee:             "BeachSoccerReferee",
		SecondReferee:                  "SecondReferee",
		ThirdReferee:                   "ThirdReferee",
		Timekeeper:                     "Timekeeper",
		FutsalReferee:                  "FutsalReferee",
		FutsalWomenReferee:             "FutsalWomenReferee",
		WomenReferee:                   "WomenReferee",
		WomenAssistantReferee:          "WomenAssistantReferee",
		VideoMatchOfficial:             "VideoMatchOfficial",
	}
	refereeRoleByName = invert(refereeRoleNames)
)

type (
	// RefereeRole is the job an official is appointed to for a season. FIFA's
	// 0 is Unknown, so a zero value is honestly unknown rather than a real
	// role.
	//
	// MainReferee stringifies to "Referee", keeping FIFA's own name for it.
	RefereeRole uint

	// Referee is a match official appointed to a season — the role field
	// covers the whole crew, not just the referee in the middle.
	//
	// Officials are appointed per season, so the same person can appear under
	// several seasons, in principle with different roles.
	Referee struct {
		RefereeID uint `json:"referee_id"`
		// AssociationCode is the member association the official is registered
		// with, e.g. "VEN".
		AssociationCode string `json:"association_code"`
		Name            string `json:"name"`
		// CountryCode is the official's country, e.g. "VEN".
		CountryCode string      `json:"country_code"`
		BirthDate   time.Time   `json:"birth_date"`
		Role        RefereeRole `json:"role"`
		// Height is in centimetres, 0 when FIFA has no figure.
		Height uint `json:"height"`
		// Weight is in kilograms, 0 when FIFA has no figure.
		Weight uint `json:"weight"`
	}
)

// String returns FIFA's name for the role, or "Unknown" for a value it
// does not recognise.
func (r RefereeRole) String() string {
	if name, ok := refereeRoleNames[r]; ok {
		return name
	}

	return "Unknown"
}

// ParseRefereeRole is the inverse of String: it maps FIFA's name for a role back to
// its value, returning UnknownRole for a name it does not recognise.
func ParseRefereeRole(s string) RefereeRole {
	if v, ok := refereeRoleByName[s]; ok {
		return v
	}

	return UnknownRole
}
