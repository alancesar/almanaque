package football

// MatchPeriod values. Numbering and names follow FIFA's swagger spec exactly
// (docs/swagger_v1.json, LiveMatchTimelineEvent.Period).
const (
	UnknownPeriod      MatchPeriod = 0
	Scheduled          MatchPeriod = 1
	PreMatch           MatchPeriod = 2
	FirstHalf          MatchPeriod = 3
	HalfTime           MatchPeriod = 4
	SecondHalf         MatchPeriod = 5
	ExtraTime          MatchPeriod = 6
	ExtraFirstHalf     MatchPeriod = 7
	ExtraHalfTime      MatchPeriod = 8
	ExtraSecondHalf    MatchPeriod = 9
	FullTime           MatchPeriod = 10
	PenaltyShootout    MatchPeriod = 11
	PostMatch          MatchPeriod = 12
	Abandoned          MatchPeriod = 13
	ThirdHalf          MatchPeriod = 14
	BreakSecondHalf    MatchPeriod = 15
	PrePenaltyShootout MatchPeriod = 16
	PreExtraTime       MatchPeriod = 17
)

var (
	matchPeriodNames = map[MatchPeriod]string{
		Scheduled:          "Scheduled",
		PreMatch:           "PreMatch",
		FirstHalf:          "FirstHalf",
		HalfTime:           "HalfTime",
		SecondHalf:         "SecondHalf",
		ExtraTime:          "ExtraTime",
		ExtraFirstHalf:     "ExtraFirstHalf",
		ExtraHalfTime:      "ExtraHalfTime",
		ExtraSecondHalf:    "ExtraSecondHalf",
		FullTime:           "FullTime",
		PenaltyShootout:    "PenaltyShootout",
		PostMatch:          "PostMatch",
		Abandoned:          "Abandoned",
		ThirdHalf:          "ThirdHalf",
		BreakSecondHalf:    "BreakSecondHalf",
		PrePenaltyShootout: "PrePenaltyShootout",
		PreExtraTime:       "PreExtraTime",
	}
	matchPeriodByName = invert(matchPeriodNames)
)

type (
	// MatchPeriod is the phase of play an event happened in. FIFA's 0 is
	// UnknownPeriod, so a zero value is honestly unknown rather than a real
	// period. A match that goes the distance walks FirstHalf through
	// PenaltyShootout; a regular-time one never emits the extra-time values.
	MatchPeriod uint
)

// String returns FIFA's name for the period, or "Unknown" for a value it
// does not recognise.
func (p MatchPeriod) String() string {
	if name, ok := matchPeriodNames[p]; ok {
		return name
	}

	return "Unknown"
}

// ParseMatchPeriod is the inverse of String: it maps FIFA's name for a period back to
// its value, returning UnknownPeriod for a name it does not recognise.
func ParseMatchPeriod(s string) MatchPeriod {
	if v, ok := matchPeriodByName[s]; ok {
		return v
	}

	return UnknownPeriod
}
