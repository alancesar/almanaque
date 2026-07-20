package football

const (
	SubstitutionReasonUnknown  SubstitutionReason = 0
	SubstitutionReasonInjury   SubstitutionReason = 1
	SubstitutionReasonTactical SubstitutionReason = 2

	// GoalType values. Numbering follows FIFA's swagger spec
	// (docs/swagger_v1.json, Goal.Type), except that FIFA spells 0 "Unknow"
	// and this does not.
	GoalTypeUnknown       GoalType = 0
	GoalTypePenalty       GoalType = 1
	GoalTypeGoal          GoalType = 2
	GoalTypeOwn           GoalType = 3
	GoalTypeSecondPenalty GoalType = 4

	// CardType values. Numbering follows FIFA's swagger spec
	// (docs/swagger_v1.json, Booking.Card).
	CardTypeUnknown      CardType = 0
	CardTypeYellow       CardType = 1
	CardTypeRed          CardType = 2
	CardTypeDoubleYellow CardType = 3
	CardTypeAll          CardType = 4

	// MatchPlayerStatus values. Numbering follows FIFA's swagger spec
	// (docs/swagger_v1.json, LiveMatchPlayer.Status), except that FIFA
	// spells 0 "Unknow" and this does not.
	MatchPlayerStatusUnknown MatchPlayerStatus = 0
	MatchPlayerStatusStart   MatchPlayerStatus = 1
	MatchPlayerStatusSub     MatchPlayerStatus = 2

	// PlayerFieldStatus values. Numbering follows FIFA's swagger spec
	// (docs/swagger_v1.json, LiveMatchPlayer.FieldStatus).
	PlayerFieldStatusUnknown PlayerFieldStatus = 0
	PlayerFieldStatusIn      PlayerFieldStatus = 1
	PlayerFieldStatusOut     PlayerFieldStatus = 2
)

type (
	GoalType uint
	CardType uint

	PlayerFieldStatus  uint
	MatchPlayerStatus  uint
	SubstitutionReason uint

	MatchDetails struct {
		MatchKey
		HomeTeam MatchTeamDetails `json:"home_team"`
		AwayTeam MatchTeamDetails `json:"away_team"`
	}

	MatchTeamDetails struct {
		TeamID        uint                       `json:"team_id"`
		Coaches       []MatchCoachDetails        `json:"coaches"`
		Players       []MatchPlayerDetails       `json:"players"`
		Staffs        []MatchStaffDetails        `json:"staffs"`
		Goals         []MatchGoalDetails         `json:"goals"`
		Bookings      []MatchBookingDetails      `json:"bookings"`
		Substitutions []MatchSubstitutionDetails `json:"substitutions"`
	}

	MatchPlayerDetails struct {
		PlayerID uint `json:"player_id"`
		// Order is the player's 0-based position in FIFA's per-team Players array.
		// It's part of the primary key because FIFA gives players no ID within a match.
		Order       uint              `json:"order"`
		ShirtNumber uint              `json:"shirt_number"`
		Status      MatchPlayerStatus `json:"status"`
		Captain     bool              `json:"captain"`
		Position    PlayerPosition    `json:"position"`
		FieldStatus PlayerFieldStatus `json:"field_status"`
	}

	MatchCoachDetails struct {
		CoachID     string `json:"coach_id"`
		CountryCode string `json:"country_code"`
		Name        string `json:"name"`
		Alias       string `json:"alias"`
		Role        uint   `json:"role"`
	}

	MatchStaffDetails struct {
		StaffID     string `json:"staff_id"`
		CountryCode string `json:"country_code"`
		Role        uint   `json:"role"`
		Name        string `json:"name"`
		Alias       string `json:"alias"`
	}

	MatchGoalDetails struct {
		TeamID   uint `json:"team_id"`
		PlayerID uint `json:"player_id"`
		// Order is the goal's 0-based position in FIFA's per-team Goals array.
		// FIFA gives goals no ID, and a player can score more than once, so
		// this is the only reliable way to tell two of a player's goals apart.
		Order          uint        `json:"order"`
		Type           GoalType    `json:"type"`
		AssistPlayerID *uint       `json:"assist_player_id"`
		Minute         string      `json:"minute"`
		Period         MatchPeriod `json:"period"`
	}

	MatchBookingDetails struct {
		TeamID   uint  `json:"team_id"`
		PlayerID *uint `json:"player_id"`
		// Order is the booking's 0-based position in FIFA's per-team Bookings
		// array. FIFA gives bookings no ID, and a player can be booked twice
		// (yellow then second-yellow), so this is the only reliable way to
		// tell two of a player's bookings apart.
		Order   uint        `json:"order"`
		CoachID *uint       `json:"coach_id"`
		StaffID *uint       `json:"staff_id"`
		Card    CardType    `json:"card"`
		Minute  string      `json:"minute"`
		Period  MatchPeriod `json:"period"`
	}

	MatchSubstitutionDetails struct {
		TeamID      uint `json:"team_id"`
		PlayerOffID uint `json:"player_off_id"`
		// PlayerOnID is nil for a handful of old matches where FIFA never
		// recorded who came on.
		PlayerOnID *uint `json:"player_on_id"`
		// Order is the substitution's 0-based position in FIFA's per-team
		// Substitutions array. FIFA gives substitutions no ID, so this is the
		// only reliable way to tell separate substitutions apart.
		Order  uint               `json:"order"`
		Minute string             `json:"minute"`
		Period MatchPeriod        `json:"period"`
		Reason SubstitutionReason `json:"reason"`
		// SubstitutePosition is where the incoming player lines up. FIFA's
		// numbering for this field matches PlayerPosition exactly.
		SubstitutePosition PlayerPosition `json:"substitute_position"`
	}
)

func (r SubstitutionReason) String() string {
	switch r {
	case SubstitutionReasonInjury:
		return "Injury"
	case SubstitutionReasonTactical:
		return "Tactical"
	default:
		return "Unknown"
	}
}

func (t GoalType) String() string {
	switch t {
	case GoalTypePenalty:
		return "Penalty"
	case GoalTypeGoal:
		return "Goal"
	case GoalTypeOwn:
		return "Own"
	case GoalTypeSecondPenalty:
		return "SecondPenalty"
	default:
		return "Unknown"
	}
}

func (c CardType) String() string {
	switch c {
	case CardTypeYellow:
		return "Yellow"
	case CardTypeRed:
		return "Red"
	case CardTypeDoubleYellow:
		return "DoubleYellow"
	case CardTypeAll:
		return "All"
	default:
		return "Unknown"
	}
}

func (s MatchPlayerStatus) String() string {
	switch s {
	case MatchPlayerStatusStart:
		return "Start"
	case MatchPlayerStatusSub:
		return "Sub"
	default:
		return "Unknown"
	}
}

func (f PlayerFieldStatus) String() string {
	switch f {
	case PlayerFieldStatusIn:
		return "In"
	case PlayerFieldStatusOut:
		return "Out"
	default:
		return "Unknown"
	}
}

func ParseSubstitutionReason(s string) SubstitutionReason {
	switch s {
	case "Injury":
		return SubstitutionReasonInjury
	case "Tactical":
		return SubstitutionReasonTactical
	default:
		return SubstitutionReasonUnknown
	}
}

func ParseGoalType(s string) GoalType {
	switch s {
	case "Penalty":
		return GoalTypePenalty
	case "Goal":
		return GoalTypeGoal
	case "Own":
		return GoalTypeOwn
	case "SecondPenalty":
		return GoalTypeSecondPenalty
	default:
		return GoalTypeUnknown
	}
}

func ParseCardType(s string) CardType {
	switch s {
	case "Yellow":
		return CardTypeYellow
	case "Red":
		return CardTypeRed
	case "DoubleYellow":
		return CardTypeDoubleYellow
	case "All":
		return CardTypeAll
	default:
		return CardTypeUnknown
	}
}

func ParseMatchPlayerStatus(s string) MatchPlayerStatus {
	switch s {
	case "Start":
		return MatchPlayerStatusStart
	case "Sub":
		return MatchPlayerStatusSub
	default:
		return MatchPlayerStatusUnknown
	}
}

func ParsePlayerFieldStatus(s string) PlayerFieldStatus {
	switch s {
	case "In":
		return PlayerFieldStatusIn
	case "Out":
		return PlayerFieldStatusOut
	default:
		return PlayerFieldStatusUnknown
	}
}
