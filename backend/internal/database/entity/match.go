package entity

import (
	"database/sql"
	"time"

	"fifa-dataset/pkg/football"
)

type (
	// Match is the database row of the match table.
	Match struct {
		MatchID                  uint           `db:"match_id"`
		CompetitionID            uint           `db:"competition_id"`
		SeasonID                 uint           `db:"season_id"`
		StageID                  uint           `db:"stage_id"`
		GroupID                  sql.NullInt64  `db:"group_id"`
		Attendance               uint           `db:"attendance"`
		Date                     time.Time      `db:"date"`
		LocalDate                time.Time      `db:"local_date"`
		HomeTeamID               uint           `db:"home_team_id"`
		HomeTeamTactics          sql.NullString `db:"home_team_tactics"`
		AwayTeamID               uint           `db:"away_team_id"`
		AwayTeamTactics          sql.NullString `db:"away_team_tactics"`
		RegularScoreHome         uint           `db:"regular_score_home"`
		RegularScoreAway         uint           `db:"regular_score_away"`
		PenaltyShootoutScoreHome sql.NullInt64  `db:"penalty_shootout_score_home"`
		PenaltyShootoutScoreAway sql.NullInt64  `db:"penalty_shootout_score_away"`
		StadiumID                uint           `db:"stadium_id"`
		MatchTime                sql.NullString `db:"match_time"`
		WinnerID                 sql.NullInt64  `db:"winner_id"`
		PlaceHolderHome          sql.NullString `db:"place_holder_home"`
		PlaceHolderAway          sql.NullString `db:"place_holder_away"`
		MatchStatus              string         `db:"match_status"`
		ResultType               string         `db:"result_type"`
		MatchNumber              uint           `db:"match_number"`
		CreatedAt                time.Time      `db:"created_at"`
		UpdatedAt                time.Time      `db:"updated_at"`
	}
)

// NewMatch maps the domain match to its database row.
func NewMatch(m football.Match) Match {
	db := Match{
		MatchID:          m.MatchID,
		CompetitionID:    m.CompetitionID,
		SeasonID:         m.SeasonID,
		StageID:          m.StageID,
		GroupID:          nullUintPtr(m.GroupID),
		Attendance:       m.Attendance,
		Date:             m.Date,
		LocalDate:        m.LocalDate,
		HomeTeamID:       m.HomeTeam.TeamID,
		AwayTeamID:       m.AwayTeam.TeamID,
		RegularScoreHome: m.RegularScore.Home,
		RegularScoreAway: m.RegularScore.Away,
		StadiumID:        m.Stadium.StadiumID,
		HomeTeamTactics:  nullStringPtr(m.HomeTeam.Tactics),
		AwayTeamTactics:  nullStringPtr(m.AwayTeam.Tactics),
		MatchTime:        nullStringPtr(m.MatchTime),
		WinnerID:         nullUintPtr(m.WinnerID),
		PlaceHolderHome:  nullStringPtr(m.PlaceHolderHome),
		PlaceHolderAway:  nullStringPtr(m.PlaceHolderAway),
		MatchStatus:      m.MatchStatus.String(),
		ResultType:       m.ResultType.String(),
		MatchNumber:      m.MatchNumber,
	}

	if m.PenaltyShootoutScore != nil {
		db.PenaltyShootoutScoreHome = sql.NullInt64{Int64: toInt64(m.PenaltyShootoutScore.Home), Valid: true}
		db.PenaltyShootoutScoreAway = sql.NullInt64{Int64: toInt64(m.PenaltyShootoutScore.Away), Valid: true}
	}

	return db
}

// ToDomain maps the database row back to its domain entity.
func (m Match) ToDomain() football.Match {
	d := football.Match{
		MatchKey: football.MatchKey{
			MatchID:       m.MatchID,
			CompetitionID: m.CompetitionID,
			SeasonID:      m.SeasonID,
			StageID:       m.StageID,
			GroupID:       uintPtr(m.GroupID),
		},
		Attendance: m.Attendance,
		Date:       m.Date,
		LocalDate:  m.LocalDate,
		HomeTeam: football.MatchTeam{
			TeamID:  m.HomeTeamID,
			Tactics: stringPtr(m.HomeTeamTactics),
		},
		AwayTeam: football.MatchTeam{
			TeamID:  m.AwayTeamID,
			Tactics: stringPtr(m.AwayTeamTactics),
		},
		RegularScore: football.Score{
			Home: m.RegularScoreHome,
			Away: m.RegularScoreAway,
		},
		Stadium: football.Stadium{
			StadiumID: m.StadiumID,
		},
		MatchTime:       stringPtr(m.MatchTime),
		WinnerID:        uintPtr(m.WinnerID),
		PlaceHolderHome: stringPtr(m.PlaceHolderHome),
		PlaceHolderAway: stringPtr(m.PlaceHolderAway),
		MatchStatus:     football.ParseMatchStatus(m.MatchStatus),
		ResultType:      football.ParseResultType(m.ResultType),
		MatchNumber:     m.MatchNumber,
	}

	if m.PenaltyShootoutScoreHome.Valid && m.PenaltyShootoutScoreAway.Valid {
		d.PenaltyShootoutScore = &football.Score{
			Home: toUint(m.PenaltyShootoutScoreHome.Int64),
			Away: toUint(m.PenaltyShootoutScoreAway.Int64),
		}
	}

	return d
}
