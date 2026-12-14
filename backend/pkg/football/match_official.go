package football

// OfficialType values. Numbering and names follow FIFA's swagger spec
// (docs/swagger_v1.json, Official.OfficialType), except that FIFA spells 0
// "Unknow" and this does not. It is not RefereeRole: the numbers match but the
// meanings do not (4 is the fourth official here, a reserve referee there).
const (
	OfficialTypeUnknown                        OfficialType = 0
	OfficialTypeMain                           OfficialType = 1
	OfficialTypeLineman1                       OfficialType = 2
	OfficialTypeLineman2                       OfficialType = 3
	OfficialTypeFourthOfficial                 OfficialType = 4
	OfficialTypeVideoAssistantReferee          OfficialType = 5
	OfficialTypeReserveReferee                 OfficialType = 6
	OfficialTypeOffsideVideoAssistantReferee   OfficialType = 7
	OfficialTypeAssistantVideoAssistantReferee OfficialType = 8
	OfficialTypeSupportVideoAssistantReferee   OfficialType = 9
	OfficialTypeReserveAssistantReferee        OfficialType = 10
	OfficialTypeSecondReferee                  OfficialType = 11
	OfficialTypeThirdReferee                   OfficialType = 12
	OfficialTypeTimekeeper                     OfficialType = 13
)

var (
	officialTypeNames = map[OfficialType]string{
		OfficialTypeMain:                           "Main",
		OfficialTypeLineman1:                       "Lineman1",
		OfficialTypeLineman2:                       "Lineman2",
		OfficialTypeFourthOfficial:                 "FourthOfficial",
		OfficialTypeVideoAssistantReferee:          "VideoAssistantReferee",
		OfficialTypeReserveReferee:                 "ReserveReferee",
		OfficialTypeOffsideVideoAssistantReferee:   "OffsideVideoAssistantReferee",
		OfficialTypeAssistantVideoAssistantReferee: "AssistantVideoAssistantReferee",
		OfficialTypeSupportVideoAssistantReferee:   "SupportVideoAssistantReferee",
		OfficialTypeReserveAssistantReferee:        "ReserveAssistantReferee",
		OfficialTypeSecondReferee:                  "SecondReferee",
		OfficialTypeThirdReferee:                   "ThirdReferee",
		OfficialTypeTimekeeper:                     "Timekeeper",
	}
	officialTypeByName = invert(officialTypeNames)
)

type (
	// OfficialType is the job an official did in one match. Unlike a
	// RefereeRole, which is an appointment for a whole season, it is per match:
	// the same person can be the fourth official in one match and a VAR in
	// another.
	OfficialType uint

	// MatchOfficial is an official of a match: the referee, the assistants, the
	// fourth official and the video assistants.
	//
	// OfficialID is the same id as Referee.RefereeID of the match's season, so
	// the two join when the season's referees are stored. It is deliberately not
	// a foreign key: the season list is a separate fetch.
	MatchOfficial struct {
		OfficialID  uint         `json:"official_id"`
		Type        OfficialType `json:"type"`
		Name        string       `json:"name"`
		ShortName   string       `json:"short_name"`
		CountryCode string       `json:"country_code"`
	}
)

// String returns FIFA's name for the type, or "Unknown" for a value it does not
// recognise.
func (t OfficialType) String() string {
	if name, ok := officialTypeNames[t]; ok {
		return name
	}

	return "Unknown"
}

// ParseOfficialType is the inverse of String: it maps a type's name back to its
// value, returning OfficialTypeUnknown for a name it does not recognise.
func ParseOfficialType(s string) OfficialType {
	if v, ok := officialTypeByName[s]; ok {
		return v
	}

	return OfficialTypeUnknown
}
