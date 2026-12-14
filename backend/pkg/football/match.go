package football

import "time"

// Values of the MatchStatus and ResultType enums.
const (
	// MatchStatus values. Numbering and names follow FIFA's swagger spec
	// exactly (docs/swagger_v1.json, CompetitionMatch.MatchStatus). They are
	// prefixed with the type because FIFA's bare names collide across enums —
	// Abandoned is also a MatchPeriod.
	//
	// 2, 5 and 6 are unassigned, and 99 sits outside the run, so a value of 2
	// is as unrecognized as a value of 50.
	MatchStatusPlayed       MatchStatus = 0
	MatchStatusToBePlayed   MatchStatus = 1
	MatchStatusLive         MatchStatus = 3
	MatchStatusAbandoned    MatchStatus = 4
	MatchStatusPostponed    MatchStatus = 7
	MatchStatusCancelled    MatchStatus = 8
	MatchStatusForfeited    MatchStatus = 9
	MatchStatusDelayed      MatchStatus = 10
	MatchStatusInterruption MatchStatus = 11
	MatchStatusLineUps      MatchStatus = 12
	MatchStatusRescheduled  MatchStatus = 13
	MatchStatusSuspended    MatchStatus = 99

	// MatchStatusUnknown is not a FIFA value — it's this package's sentinel
	// for a string ParseMatchStatus doesn't recognize (e.g. round-tripping a
	// database row written before some MatchStatus was added). It has no
	// FIFA number of its own, so it sits past MatchStatusSuspended's 99.
	MatchStatusUnknown MatchStatus = 100

	// ResultType values. Numbering and names follow FIFA's swagger spec
	// (docs/swagger_v1.json, CompetitionMatch.ResultType), except that FIFA
	// spells 0 "Unknow" and this does not.
	ResultTypeUnknown             ResultType = 0
	ResultTypeNormalResult        ResultType = 1
	ResultTypePenaltyShootout     ResultType = 2
	ResultTypeExtraTime           ResultType = 3
	ResultTypeAggregated          ResultType = 4
	ResultTypeAggregatedExtraTime ResultType = 5
	ResultTypeAwayGoal            ResultType = 6
	ResultTypeAwayGoalExtraTime   ResultType = 7
	ResultTypeGoldenGoal          ResultType = 8
	ResultTypeSilverGoal          ResultType = 9
	ResultTypeTossOfCoin          ResultType = 10
	ResultTypeForfeit             ResultType = 11
	ResultTypeAwarded             ResultType = 12
)

type (
	// MatchStatus is where a match sits in its lifecycle. FIFA's 0 is
	// MatchStatusPlayed — a real, meaningful zero, so an absent status reads
	// as a played match.
	//
	// Only Played and ToBePlayed have been observed live: the rest need a
	// match to actually be abandoned, forfeited or suspended.
	MatchStatus uint

	// ResultType is how a match's result came about. FIFA's 0 means unknown
	// and is what a not-yet-played match carries.
	//
	// A World Cup season only produces 0-3. The aggregate and away-goal values
	// need two-legged ties, and golden/silver goal are abolished, so those
	// branches are unlikely to be seen from this competition.
	ResultType uint

	// MatchTeam is one side of a Match. Only Team.TeamID is populated — the
	// calendar endpoint sends nothing else about the team, so fill the rest
	// via fifa.Client.GetTeam if you need it.
	MatchTeam struct {
		// TeamID is 0 while the side is not decided yet — a knockout slot or a
		// playoff berth, which PlaceHolderHome/PlaceHolderAway label. FIFA
		// teams never have ID 0, so it is not a pointer; the database stores
		// it as NULL.
		TeamID uint `json:"team_id"`
		// Tactics is the formation the side lined up in, e.g. "4-2-3-1". Nil
		// until the match is played.
		Tactics *string `json:"tactics,omitempty"`
	}

	// Score is a goal tally for both sides of a match.
	Score struct {
		Home uint `json:"home"`
		Away uint `json:"away"`
	}

	// MatchKey identifies a match within its competition, season, stage and optional
	// group. Match-scoped entities embed it.
	MatchKey struct {
		MatchID       uint `json:"match_id"`
		CompetitionID uint `json:"competition_id"`
		SeasonID      uint `json:"season_id"`
		StageID       uint `json:"stage_id"`
		// GroupID is nil for knockout matches, which belong to a stage but no group.
		GroupID *uint `json:"group_id,omitempty"`
	}

	// Match is a fixture, played or scheduled — MatchStatus tells which.
	// Everything about the result is nil or zero until it has been played.
	Match struct {
		MatchKey
		// Attendance is 0 for a match that has not been played (NULL in the
		// database).
		Attendance uint `json:"attendance"`
		// Date is kickoff in UTC.
		Date time.Time `json:"date"`
		// LocalDate is kickoff as a wall clock at the stadium. FIFA stamps it
		// with a "Z" it does not honour — a 13:00 kickoff in Mexico City is
		// sent as 13:00Z while Date says 19:00Z — so LocalDate is only good
		// for display, never for comparing against Date or ordering fixtures.
		LocalDate time.Time `json:"local_date"`
		HomeTeam  MatchTeam `json:"home_team"`
		AwayTeam  MatchTeam `json:"away_team"`
		// RegularScore is the score play finished on — extra time included,
		// penalties excluded. A shootout win reads 1-1 here. It is 0-0 for a
		// match with MatchStatusToBePlayed, which the database stores as NULL:
		// check MatchStatus before showing it.
		RegularScore Score `json:"regular_score"`
		// PenaltyShootoutScore is the shootout tally, nil unless the match
		// went to penalties (ResultType 2).
		PenaltyShootoutScore *Score `json:"penalty_shootout_score,omitempty"`
		// Stadium carries only StadiumID and Name from the calendar endpoint.
		Stadium Stadium `json:"stadium"`
		// MatchTime is the clock at the match's final event, e.g. "98'" —
		// stoppage time included, so it overruns 90' and 120'. Nil until the
		// match is played.
		MatchTime *string `json:"match_time,omitempty"`
		// WinnerID is the winning team's ID. Nil for a draw as well as for a
		// match not yet played, so check MatchStatus to tell the two apart.
		WinnerID *uint `json:"winner_id,omitempty"`
		// PlaceHolderHome and PlaceHolderAway label each side's bracket slot,
		// and FIFA sends them whether or not the teams are known: "A1" for the
		// first side in Group A, "1E" for the winner of Group E, "3ABCDF" for
		// a best third place, "W91" for the winner of match 91.
		PlaceHolderHome *string     `json:"place_holder_home,omitempty"`
		PlaceHolderAway *string     `json:"place_holder_away,omitempty"`
		MatchStatus     MatchStatus `json:"match_status"`
		ResultType      ResultType  `json:"result_type"`
		// MatchNumber is FIFA's fixture number within the season, counting
		// from 1. It follows the bracket rather than the calendar, so it is
		// not a chronological ordering.
		MatchNumber uint `json:"match_number"`
		// IFESID is the match's key in the fdh-api (FIFA's advanced statistics),
		// which does not use MatchID. 0 when FIFA sent none (NULL in the
		// database).
		IFESID uint `json:"ifes_id,omitempty"`
		// HomePossession and AwayPossession are api.fifa.com's ball possession, a
		// percentage (0-100). Nil when FIFA sent none: 0 would be a real, wrong value.
		HomePossession *float64 `json:"home_possession,omitempty"`
		AwayPossession *float64 `json:"away_possession,omitempty"`
	}
)

func (s MatchStatus) String() string {
	switch s {
	case MatchStatusPlayed:
		return "Played"
	case MatchStatusToBePlayed:
		return "ToBePlayed"
	case MatchStatusLive:
		return "Live"
	case MatchStatusAbandoned:
		return "Abandoned"
	case MatchStatusPostponed:
		return "Postponed"
	case MatchStatusCancelled:
		return "Cancelled"
	case MatchStatusForfeited:
		return "Forfeited"
	case MatchStatusDelayed:
		return "Delayed"
	case MatchStatusInterruption:
		return "Interruption"
	case MatchStatusLineUps:
		return "LineUps"
	case MatchStatusRescheduled:
		return "Rescheduled"
	case MatchStatusSuspended:
		return "Suspended"
	default:
		return "Unknown"
	}
}

func (r ResultType) String() string {
	switch r {
	case ResultTypeNormalResult:
		return "NormalResult"
	case ResultTypePenaltyShootout:
		return "PenaltyShootout"
	case ResultTypeExtraTime:
		return "ExtraTime"
	case ResultTypeAggregated:
		return "Aggregated"
	case ResultTypeAggregatedExtraTime:
		return "AggregatedExtraTime"
	case ResultTypeAwayGoal:
		return "AwayGoal"
	case ResultTypeAwayGoalExtraTime:
		return "AwayGoalExtraTime"
	case ResultTypeGoldenGoal:
		return "GoldenGoal"
	case ResultTypeSilverGoal:
		return "SilverGoal"
	case ResultTypeTossOfCoin:
		return "TossOfCoin"
	case ResultTypeForfeit:
		return "Forfeit"
	case ResultTypeAwarded:
		return "Awarded"
	default:
		return "Unknown"
	}
}

// ParseMatchStatus is the inverse of MatchStatus.String: it maps FIFA's name for a value back to the
// MatchStatus, returning MatchStatusUnknown for a name it does not recognise.
func ParseMatchStatus(s string) MatchStatus {
	switch s {
	case "Played":
		return MatchStatusPlayed
	case "ToBePlayed":
		return MatchStatusToBePlayed
	case "Live":
		return MatchStatusLive
	case "Abandoned":
		return MatchStatusAbandoned
	case "Postponed":
		return MatchStatusPostponed
	case "Cancelled":
		return MatchStatusCancelled
	case "Forfeited":
		return MatchStatusForfeited
	case "Delayed":
		return MatchStatusDelayed
	case "Interruption":
		return MatchStatusInterruption
	case "LineUps":
		return MatchStatusLineUps
	case "Rescheduled":
		return MatchStatusRescheduled
	case "Suspended":
		return MatchStatusSuspended
	default:
		return MatchStatusUnknown
	}
}

// ParseResultType is the inverse of ResultType.String: it maps FIFA's name for a value back to the
// ResultType, returning ResultTypeUnknown for a name it does not recognise.
func ParseResultType(s string) ResultType {
	switch s {
	case "NormalResult":
		return ResultTypeNormalResult
	case "PenaltyShootout":
		return ResultTypePenaltyShootout
	case "ExtraTime":
		return ResultTypeExtraTime
	case "Aggregated":
		return ResultTypeAggregated
	case "AggregatedExtraTime":
		return ResultTypeAggregatedExtraTime
	case "AwayGoal":
		return ResultTypeAwayGoal
	case "AwayGoalExtraTime":
		return ResultTypeAwayGoalExtraTime
	case "GoldenGoal":
		return ResultTypeGoldenGoal
	case "SilverGoal":
		return ResultTypeSilverGoal
	case "TossOfCoin":
		return ResultTypeTossOfCoin
	case "Forfeit":
		return ResultTypeForfeit
	case "Awarded":
		return ResultTypeAwarded
	default:
		return ResultTypeUnknown
	}
}
