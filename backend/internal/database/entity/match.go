package entity

import (
	"time"

	"fifa-dataset/pkg/football"
)

type (
	// Match is the database row of the match table.
	Match struct {
		MatchID                  uint      `db:"match_id"`
		CompetitionID            uint      `db:"competition_id"`
		SeasonID                 uint      `db:"season_id"`
		StageID                  uint      `db:"stage_id"`
		GroupID                  *uint     `db:"group_id"`
		Attendance               uint      `db:"attendance"`
		Date                     time.Time `db:"date"`
		LocalDate                time.Time `db:"local_date"`
		HomeTeamID               uint      `db:"home_team_id"`
		HomeTeamTactics          *string   `db:"home_team_tactics"`
		AwayTeamID               uint      `db:"away_team_id"`
		AwayTeamTactics          *string   `db:"away_team_tactics"`
		RegularScoreHome         uint      `db:"regular_score_home"`
		RegularScoreAway         uint      `db:"regular_score_away"`
		PenaltyShootoutScoreHome *uint     `db:"penalty_shootout_score_home"`
		PenaltyShootoutScoreAway *uint     `db:"penalty_shootout_score_away"`
		StadiumID                uint      `db:"stadium_id"`
		MatchTime                *string   `db:"match_time"`
		WinnerID                 *uint     `db:"winner_id"`
		PlaceHolderHome          *string   `db:"place_holder_home"`
		PlaceHolderAway          *string   `db:"place_holder_away"`
		MatchStatus              string    `db:"match_status"`
		ResultType               string    `db:"result_type"`
		MatchNumber              uint      `db:"match_number"`
		CreatedAt                time.Time `db:"created_at"`
		UpdatedAt                time.Time `db:"updated_at"`
	}
)

// NewMatch maps the domain match to its database row.
func NewMatch(m football.Match) Match {
	db := Match{
		MatchID:          m.MatchID,
		CompetitionID:    m.CompetitionID,
		SeasonID:         m.SeasonID,
		StageID:          m.StageID,
		GroupID:          m.GroupID,
		Attendance:       m.Attendance,
		Date:             m.Date,
		LocalDate:        m.LocalDate,
		HomeTeamID:       m.HomeTeam.TeamID,
		AwayTeamID:       m.AwayTeam.TeamID,
		RegularScoreHome: m.RegularScore.Home,
		RegularScoreAway: m.RegularScore.Away,
		StadiumID:        m.Stadium.StadiumID,
		HomeTeamTactics:  m.HomeTeam.Tactics,
		AwayTeamTactics:  m.AwayTeam.Tactics,
		MatchTime:        m.MatchTime,
		WinnerID:         m.WinnerID,
		PlaceHolderHome:  m.PlaceHolderHome,
		PlaceHolderAway:  m.PlaceHolderAway,
		MatchStatus:      m.MatchStatus.String(),
		ResultType:       m.ResultType.String(),
		MatchNumber:      m.MatchNumber,
	}

	if m.PenaltyShootoutScore != nil {
		db.PenaltyShootoutScoreHome = new(m.PenaltyShootoutScore.Home)
		db.PenaltyShootoutScoreAway = new(m.PenaltyShootoutScore.Away)
	}

	return db
}

// TableName returns the name of the table the row is stored in.
func (m Match) TableName() string {
	return "match"
}

// ToDomain maps the database row back to its domain entity.
func (m Match) ToDomain() football.Match {
	d := football.Match{
		MatchKey: football.MatchKey{
			MatchID:       m.MatchID,
			CompetitionID: m.CompetitionID,
			SeasonID:      m.SeasonID,
			StageID:       m.StageID,
			GroupID:       m.GroupID,
		},
		Attendance: m.Attendance,
		Date:       m.Date,
		LocalDate:  m.LocalDate,
		HomeTeam: football.MatchTeam{
			TeamID:  m.HomeTeamID,
			Tactics: m.HomeTeamTactics,
		},
		AwayTeam: football.MatchTeam{
			TeamID:  m.AwayTeamID,
			Tactics: m.AwayTeamTactics,
		},
		RegularScore: football.Score{
			Home: m.RegularScoreHome,
			Away: m.RegularScoreAway,
		},
		Stadium: football.Stadium{
			StadiumID: m.StadiumID,
		},
		MatchTime:       m.MatchTime,
		WinnerID:        m.WinnerID,
		PlaceHolderHome: m.PlaceHolderHome,
		PlaceHolderAway: m.PlaceHolderAway,
		MatchStatus:     football.ParseMatchStatus(m.MatchStatus),
		ResultType:      football.ParseResultType(m.ResultType),
		MatchNumber:     m.MatchNumber,
	}

	if m.PenaltyShootoutScoreHome != nil && m.PenaltyShootoutScoreAway != nil {
		d.PenaltyShootoutScore = &football.Score{
			Home: *m.PenaltyShootoutScoreHome,
			Away: *m.PenaltyShootoutScoreAway,
		}
	}

	return d
}
