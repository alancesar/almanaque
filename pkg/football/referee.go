package football

import (
	"time"
)

const (
	// RefereeRole values. Numbering and names follow FIFA's swagger spec
	// exactly (docs/swagger_v1.json, Referee.Role), which covers officials for
	// futsal and beach soccer alongside the football ones.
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

func (r RefereeRole) String() string {
	switch r {
	case MainReferee:
		return "Referee"
	case AssistantReferee:
		return "AssistantReferee"
	case VideoAssistantReferee:
		return "VideoAssistantReferee"
	case ReserveReferee:
		return "ReserveReferee"
	case AssistantVideoAssistantReferee:
		return "AssistantVideoAssistantReferee"
	case OffsideVideoAssistantReferee:
		return "OffsideVideoAssistantReferee"
	case SupportVideoAssistantReferee:
		return "SupportVideoAssistantReferee"
	case BeachSoccerReferee:
		return "BeachSoccerReferee"
	case SecondReferee:
		return "SecondReferee"
	case ThirdReferee:
		return "ThirdReferee"
	case Timekeeper:
		return "Timekeeper"
	case FutsalReferee:
		return "FutsalReferee"
	case FutsalWomenReferee:
		return "FutsalWomenReferee"
	case WomenReferee:
		return "WomenReferee"
	case WomenAssistantReferee:
		return "WomenAssistantReferee"
	case VideoMatchOfficial:
		return "VideoMatchOfficial"
	default:
		return "Unknown"
	}
}

func ParseRefereeRole(s string) RefereeRole {
	switch s {
	case "Referee":
		return MainReferee
	case "AssistantReferee":
		return AssistantReferee
	case "VideoAssistantReferee":
		return VideoAssistantReferee
	case "ReserveReferee":
		return ReserveReferee
	case "AssistantVideoAssistantReferee":
		return AssistantVideoAssistantReferee
	case "OffsideVideoAssistantReferee":
		return OffsideVideoAssistantReferee
	case "SupportVideoAssistantReferee":
		return SupportVideoAssistantReferee
	case "BeachSoccerReferee":
		return BeachSoccerReferee
	case "SecondReferee":
		return SecondReferee
	case "ThirdReferee":
		return ThirdReferee
	case "Timekeeper":
		return Timekeeper
	case "FutsalReferee":
		return FutsalReferee
	case "FutsalWomenReferee":
		return FutsalWomenReferee
	case "WomenReferee":
		return WomenReferee
	case "WomenAssistantReferee":
		return WomenAssistantReferee
	case "VideoMatchOfficial":
		return VideoMatchOfficial
	default:
		return UnknownRole
	}
}
