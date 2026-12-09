package football

// AgeType values. Numbering and names follow FIFA's swagger spec exactly
// (docs/swagger_v1.json, Competition.AgeType and Team.AgeType).
const (
	UnknownAgeType AgeType = 0
	Under17        AgeType = 1
	Under18        AgeType = 2
	Under19        AgeType = 3
	Under20        AgeType = 4
	Olympic        AgeType = 5
	YouthOlympic   AgeType = 6
	Main           AgeType = 7
	Under13        AgeType = 8
	Under14        AgeType = 9
	Under15        AgeType = 10
	Under16        AgeType = 11
	Under21        AgeType = 12
	Under22        AgeType = 13
	Under23        AgeType = 14
)

var (
	ageTypeNames = map[AgeType]string{
		Under17:      "Under17",
		Under18:      "Under18",
		Under19:      "Under19",
		Under20:      "Under20",
		Olympic:      "Olympic",
		YouthOlympic: "YouthOlympic",
		Main:         "Main",
		Under13:      "Under13",
		Under14:      "Under14",
		Under15:      "Under15",
		Under16:      "Under16",
		Under21:      "Under21",
		Under22:      "Under22",
		Under23:      "Under23",
	}
	ageTypeByName = invert(ageTypeNames)
)

type (
	// AgeType is the age category of a competition or team (e.g. Main, Under20,
	// Olympic). FIFA's 0 is UnknownAgeType, so a zero value is honestly unknown
	// rather than a real category.
	AgeType uint
)

// String returns FIFA's name for the age type, or "Unknown" for a value it does
// not recognise.
func (a AgeType) String() string {
	if name, ok := ageTypeNames[a]; ok {
		return name
	}

	return "Unknown"
}

// IsKnown reports whether the age type is a recognised FIFA category rather
// than UnknownAgeType or an out-of-range value.
func (a AgeType) IsKnown() bool {
	_, ok := ageTypeNames[a]

	return ok
}

// ParseAgeType is the inverse of String: it maps FIFA's name for an age type
// back to its value, returning UnknownAgeType for a name it does not recognise.
func ParseAgeType(s string) AgeType {
	if v, ok := ageTypeByName[s]; ok {
		return v
	}

	return UnknownAgeType
}
