package football

// Values of the enums used by match details: SubstitutionReason, GoalType, CardType,
// MatchPlayerStatus and PlayerFieldStatus.
const (
	// SubstitutionReason values. A zero value is SubstitutionReasonUnknown.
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
	// GoalType is how a goal was scored: open play, penalty, own goal and so on.
	GoalType uint
	// CardType is the kind of card a booking carries.
	CardType uint

	// PlayerFieldStatus says whether a player is in the game or out of it.
	PlayerFieldStatus uint
	// MatchPlayerStatus says whether a player started the match or came on as a substitute.
	MatchPlayerStatus uint
	// SubstitutionReason is why a substitution was made.
	SubstitutionReason uint

	// MatchDetails is what FIFA reports about a match beyond its fixture: both team
	// sheets, with their lineups, goals, bookings and substitutions.
	MatchDetails struct {
		MatchKey
		HomeTeam TeamSheet `json:"home_team"`
		AwayTeam TeamSheet `json:"away_team"`
	}

	// TeamSheet is one team's side of a match: its coaches, players and staff, plus
	// the goals, bookings and substitutions that happened for it.
	TeamSheet struct {
		TeamID        uint                       `json:"team_id"`
		Coaches       []MatchCoachDetails        `json:"coaches"`
		Players       []MatchPlayerDetails       `json:"players"`
		Staffs        []MatchStaffDetails        `json:"staffs"`
		Goals         []MatchGoalDetails         `json:"goals"`
		Bookings      []MatchBookingDetails      `json:"bookings"`
		Substitutions []MatchSubstitutionDetails `json:"substitutions"`
	}

	// MatchPlayerDetails is a player's appearance in a match: shirt number, position
	// and whether they started.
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
		// LineupX and LineupY are the starter's pitch coordinates on FIFA's grid
		// (x 2-18, y 1-12, goalkeeper at the bottom). 0 means absent: substitutes
		// and every 2026 match carry none, and no real starter sits at 0.
		LineupX float32 `json:"lineup_x"`
		LineupY float32 `json:"lineup_y"`
	}

	// MatchCoachDetails is a coach listed for a team in a match.
	MatchCoachDetails struct {
		CoachID     string `json:"coach_id"`
		CountryCode string `json:"country_code"`
		Name        string `json:"name"`
		Alias       string `json:"alias"`
		Role        uint   `json:"role"`
	}

	// MatchStaffDetails is a member of a team's staff listed for a match.
	MatchStaffDetails struct {
		StaffID     string `json:"staff_id"`
		CountryCode string `json:"country_code"`
		Role        uint   `json:"role"`
		Name        string `json:"name"`
		Alias       string `json:"alias"`
	}

	// MatchGoalDetails is a goal scored in a match: who scored it, who assisted and
	// when.
	MatchGoalDetails struct {
		TeamID   uint `json:"team_id"`
		PlayerID uint `json:"player_id"`
		// Order is the goal's 0-based position in FIFA's per-team Goals array.
		// FIFA gives goals no ID, and a player can score more than once, so
		// this is the only reliable way to tell two of a player's goals apart.
		Order uint     `json:"order"`
		Type  GoalType `json:"type"`
		// ConcededGoalkeeperID is the goalkeeper who conceded the goal. It
		// comes from FIFA's IdAssistPlayer, which in 2022 holds the beaten
		// goalkeeper (not an assister) and in 2026 is null. Real assists are
		// MatchAssist.
		ConcededGoalkeeperID *uint       `json:"conceded_goalkeeper_id"`
		Minute               string      `json:"minute"`
		Period               MatchPeriod `json:"period"`
	}

	// MatchBookingDetails is a card shown during a match, to a player, a coach or a
	// member of staff.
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

	// MatchSubstitutionDetails is a substitution made during a match.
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

// ParseSubstitutionReason is the inverse of SubstitutionReason.String: it maps FIFA's name for a value back to the
// SubstitutionReason, returning SubstitutionReasonUnknown for a name it does not recognise.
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

// ParseGoalType is the inverse of GoalType.String: it maps FIFA's name for a value back to the
// GoalType, returning GoalTypeUnknown for a name it does not recognise.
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

// ParseCardType is the inverse of CardType.String: it maps FIFA's name for a value back to the
// CardType, returning CardTypeUnknown for a name it does not recognise.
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

// ParseMatchPlayerStatus is the inverse of MatchPlayerStatus.String: it maps FIFA's name for a value back to the
// MatchPlayerStatus, returning MatchPlayerStatusUnknown for a name it does not recognise.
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

// ParsePlayerFieldStatus is the inverse of PlayerFieldStatus.String: it maps FIFA's name for a value back to the
// PlayerFieldStatus, returning PlayerFieldStatusUnknown for a name it does not recognise.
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
