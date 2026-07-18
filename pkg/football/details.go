package football

import "time"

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
		// Attendance is 0 for a match that has not been played.
		Attendance uint `json:"attendance"`
		// Date is kickoff in UTC.
		Date time.Time `json:"date"`
		// LocalDate is kickoff as a wall clock at the stadium. See Match.LocalDate.
		LocalDate time.Time        `json:"local_date"`
		HomeTeam  MatchTeamDetails `json:"home_team"`
		AwayTeam  MatchTeamDetails `json:"away_team"`
		// RegularScore is the score play finished on — extra time included,
		// penalties excluded. A shootout win reads 1-1 here.
		RegularScore Score `json:"regular_score"`
		// PenaltyShootoutScore is the shootout tally, nil unless the match
		// went to penalties (ResultType 2).
		PenaltyShootoutScore *Score `json:"penalty_shootout_score,omitempty"`
		// Stadium carries only StadiumID, Name and CityID.
		Stadium Stadium `json:"stadium"`
		// MatchTime is the clock at the match's final event, e.g. "98'" —
		// stoppage time included, so it overruns 90' and 120'. Nil until the
		// match is played.
		MatchTime *string `json:"match_time,omitempty"`
		// WinnerID is the winning team's ID. Nil for a draw as well as for a
		// match not yet played, so check MatchStatus to tell the two apart.
		WinnerID    *uint       `json:"winner_id,omitempty"`
		MatchStatus MatchStatus `json:"match_status"`
		ResultType  ResultType  `json:"result_type"`
		// MatchNumber is FIFA's fixture number within the season, counting
		// from 1. It follows the bracket rather than the calendar, so it is
		// not a chronological ordering.
		MatchNumber uint `json:"match_number"`
	}

	MatchTeamDetails struct {
		TeamID        uint                       `json:"team_id"`
		TeamName      string                     `json:"team_name"`
		Coaches       []MatchCoachDetails        `json:"coaches"`
		Players       []MatchPlayerDetails       `json:"players"`
		Staffs        []MatchStaffDetails        `json:"staffs"`
		Goals         []MatchGoalDetails         `json:"goals"`
		Bookings      []MatchBookingDetails      `json:"bookings"`
		Substitutions []MatchSubstitutionDetails `json:"substitutions"`
	}

	MatchPlayerDetails struct {
		Player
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
		TeamID         uint        `json:"team_id"`
		PlayerID       uint        `json:"player_id"`
		Type           GoalType    `json:"type"`
		AssistPlayerID *uint       `json:"assist_player_id"`
		Minute         string      `json:"minute"`
		Period         MatchPeriod `json:"period"`
	}

	MatchBookingDetails struct {
		TeamID   uint        `json:"team_id"`
		PlayerID *uint       `json:"player_id"`
		CoachID  *uint       `json:"coach_id"`
		StaffID  *uint       `json:"staff_id"`
		Card     CardType    `json:"card"`
		Minute   string      `json:"minute"`
		Period   MatchPeriod `json:"period"`
	}

	MatchSubstitutionDetails struct {
		TeamID      uint               `json:"team_id"`
		PlayerOffID uint               `json:"player_off_id"`
		PlayerOnID  uint               `json:"player_on_id"`
		Minute      string             `json:"minute"`
		Period      MatchPeriod        `json:"period"`
		Reason      SubstitutionReason `json:"reason"`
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
