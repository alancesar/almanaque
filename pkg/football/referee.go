package football

import (
	"time"
)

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

type (
	RefereeRole uint

	Referee struct {
		RefereeID       uint        `json:"referee_id"`
		AssociationCode string      `json:"association_code"`
		Name            string      `json:"name"`
		Alias           string      `json:"alias"`
		CountryCode     string      `json:"country_code"`
		BirthDate       time.Time   `json:"birth_date"`
		Role            RefereeRole `json:"role"`
		Height          uint        `json:"height"`
		Weight          uint        `json:"weight"`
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
