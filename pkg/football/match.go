package football

import "time"

type (
	// MatchStatus is where a match sits in its lifecycle. Numbering follows
	// FIFA's swagger spec (docs/swagger_v1.json, CompetitionMatch.MatchStatus):
	//
	//	0=Played        1=ToBePlayed   3=Live       4=Abandoned
	//	7=Postponed     8=Cancelled    9=Forfeited  10=Delayed
	//	11=Interruption 12=LineUps     13=Rescheduled
	//	99=Suspended
	//
	// 2, 5 and 6 are unassigned. Note 0 (Played) is a meaningful zero, so an
	// absent status reads as a played match.
	//
	// The named constants and String are still to be written — see
	// docs/match-open-questions.md item 1. Only Played and ToBePlayed have
	// been observed live.
	MatchStatus uint

	// ResultType is how a match's result came about. Numbering follows FIFA's
	// swagger spec (docs/swagger_v1.json, CompetitionMatch.ResultType), whose
	// spelling of 0 is FIFA's own:
	//
	//	0=Unknow      1=NormalResult         2=PenaltyShootout  3=ExtraTime
	//	4=Aggregated  5=AggregatedExtraTime  6=AwayGoal         7=AwayGoalExtraTime
	//	8=GoldenGoal  9=SilverGoal           10=TossOfCoin      11=Forfeit
	//	12=Awarded
	//
	// A not-yet-played match carries 0. The named constants and String are
	// still to be written — see docs/match-open-questions.md item 2. Only 0-3
	// occur in a World Cup season; the aggregate and away-goal values need a
	// two-legged competition format.
	ResultType uint

	// MatchTeam is one side of a Match. Only Team.TeamID is populated — the
	// calendar endpoint sends nothing else about the team, so fill the rest
	// via fifa.Client.GetTeam if you need it.
	MatchTeam struct {
		Team Team `json:"team"`
		// Tactics is the formation the side lined up in, e.g. "4-2-3-1". Nil
		// until the match is played.
		Tactics *string `json:"tactics,omitempty"`
	}

	// Score is a goal tally for both sides of a match.
	Score struct {
		Home uint `json:"home"`
		Away uint `json:"away"`
	}

	// Match is a fixture, played or scheduled — MatchStatus tells which.
	// Everything about the result is nil or zero until it has been played.
	Match struct {
		MatchID       uint `json:"match_id"`
		CompetitionID uint `json:"competition_id"`
		SeasonID      uint `json:"season_id"`
		StageID       uint `json:"stage_id"`
		// GroupID is nil for knockout matches, which belong to a stage but no
		// group.
		GroupID *uint `json:"group_id,omitempty"`
		// Attendance is 0 for a match that has not been played.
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
		// penalties excluded. A shootout win reads 1-1 here.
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
	}
)

func (m MatchTeam) GetTeamID() uint {
	return m.Team.TeamID
}
