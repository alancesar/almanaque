package football

import "time"

type (
	MatchStatus uint
	ResultType  uint

	MatchTeam struct {
		Team    Team    `json:"team"`
		Tactics *string `json:"tactics,omitempty"`
	}

	Score struct {
		Home uint `json:"home"`
		Away uint `json:"away"`
	}

	Match struct {
		MatchID              uint        `json:"match_id"`
		CompetitionID        uint        `json:"competition_id"`
		SeasonID             uint        `json:"season_id"`
		StageID              uint        `json:"stage_id"`
		GroupID              *uint       `json:"group_id,omitempty"`
		Attendance           uint        `json:"attendance"`
		Date                 time.Time   `json:"date"`
		LocalDate            time.Time   `json:"local_date"`
		HomeTeam             MatchTeam   `json:"home_team"`
		AwayTeam             MatchTeam   `json:"away_team"`
		RegularScore         Score       `json:"regular_score"`
		PenaltyShootoutScore *Score      `json:"penalty_shootout_score,omitempty"`
		Stadium              Stadium     `json:"stadium"`
		MatchTime            *string     `json:"match_time,omitempty"`
		WinnerID             *uint       `json:"winner_id,omitempty"`
		PlaceHolderHome      *string     `json:"place_holder_home,omitempty"`
		PlaceHolderAway      *string     `json:"place_holder_away,omitempty"`
		MatchStatus          MatchStatus `json:"match_status"`
		ResultType           ResultType  `json:"result_type"`
		MatchNumber          uint        `json:"match_number"`
	}
)

func (m MatchTeam) GetTeamID() uint {
	return m.Team.TeamID
}
