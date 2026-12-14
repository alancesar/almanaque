package entity

import (
	"database/sql"
	"time"

	"almanaque/pkg/football"
)

type (
	// Match is the database row of the match table.
	Match struct {
		MatchID                  uint            `db:"match_id"`
		CompetitionID            uint            `db:"competition_id"`
		SeasonID                 uint            `db:"season_id"`
		StageID                  uint            `db:"stage_id"`
		GroupID                  sql.NullInt64   `db:"group_id"`
		Attendance               sql.NullInt64   `db:"attendance"`
		Date                     time.Time       `db:"date"`
		LocalDate                time.Time       `db:"local_date"`
		HomeTeamID               sql.NullInt64   `db:"home_team_id"`
		HomeTeamTactics          sql.NullString  `db:"home_team_tactics"`
		AwayTeamID               sql.NullInt64   `db:"away_team_id"`
		AwayTeamTactics          sql.NullString  `db:"away_team_tactics"`
		RegularScoreHome         sql.NullInt64   `db:"regular_score_home"`
		RegularScoreAway         sql.NullInt64   `db:"regular_score_away"`
		PenaltyShootoutScoreHome sql.NullInt64   `db:"penalty_shootout_score_home"`
		PenaltyShootoutScoreAway sql.NullInt64   `db:"penalty_shootout_score_away"`
		StadiumID                uint            `db:"stadium_id"`
		MatchTime                sql.NullString  `db:"match_time"`
		WinnerID                 sql.NullInt64   `db:"winner_id"`
		PlaceHolderHome          sql.NullString  `db:"place_holder_home"`
		PlaceHolderAway          sql.NullString  `db:"place_holder_away"`
		MatchStatus              string          `db:"match_status"`
		ResultType               string          `db:"result_type"`
		MatchNumber              uint            `db:"match_number"`
		IFESID                   sql.NullInt64   `db:"ifes_id"`
		HomePossession           sql.NullFloat64 `db:"home_possession"`
		AwayPossession           sql.NullFloat64 `db:"away_possession"`
		Timestamps
	}
)

// NewMatch maps the domain match to its database row.
func NewMatch(m football.Match) Match {
	db := Match{
		MatchID:         m.MatchID,
		CompetitionID:   m.CompetitionID,
		SeasonID:        m.SeasonID,
		StageID:         m.StageID,
		GroupID:         nullUintPtr(m.GroupID),
		Attendance:      nullUint(m.Attendance),
		Date:            m.Date,
		LocalDate:       m.LocalDate,
		HomeTeamID:      nullUint(m.HomeTeam.TeamID),
		AwayTeamID:      nullUint(m.AwayTeam.TeamID),
		StadiumID:       m.Stadium.StadiumID,
		HomeTeamTactics: nullStringPtr(m.HomeTeam.Tactics),
		AwayTeamTactics: nullStringPtr(m.AwayTeam.Tactics),
		MatchTime:       nullStringPtr(m.MatchTime),
		WinnerID:        nullUintPtr(m.WinnerID),
		PlaceHolderHome: nullStringPtr(m.PlaceHolderHome),
		PlaceHolderAway: nullStringPtr(m.PlaceHolderAway),
		MatchStatus:     m.MatchStatus.String(),
		ResultType:      m.ResultType.String(),
		MatchNumber:     m.MatchNumber,
		IFESID:          nullUint(m.IFESID),
		HomePossession:  nullFloatPtr(m.HomePossession),
		AwayPossession:  nullFloatPtr(m.AwayPossession),
	}

	// A match not yet played has no score, which is not 0-0.
	if m.MatchStatus != football.MatchStatusToBePlayed {
		db.RegularScoreHome = sql.NullInt64{Int64: toInt64(m.RegularScore.Home), Valid: true}
		db.RegularScoreAway = sql.NullInt64{Int64: toInt64(m.RegularScore.Away), Valid: true}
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
		Attendance: uintVal(m.Attendance),
		Date:       m.Date,
		LocalDate:  m.LocalDate,
		HomeTeam: football.MatchTeam{
			TeamID:  uintVal(m.HomeTeamID),
			Tactics: stringPtr(m.HomeTeamTactics),
		},
		AwayTeam: football.MatchTeam{
			TeamID:  uintVal(m.AwayTeamID),
			Tactics: stringPtr(m.AwayTeamTactics),
		},
		RegularScore: football.Score{
			Home: uintVal(m.RegularScoreHome),
			Away: uintVal(m.RegularScoreAway),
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
		IFESID:          uintVal(m.IFESID),
		HomePossession:  floatPtr(m.HomePossession),
		AwayPossession:  floatPtr(m.AwayPossession),
	}

	if m.PenaltyShootoutScoreHome.Valid && m.PenaltyShootoutScoreAway.Valid {
		d.PenaltyShootoutScore = &football.Score{
			Home: toUint(m.PenaltyShootoutScoreHome.Int64),
			Away: toUint(m.PenaltyShootoutScoreAway.Int64),
		}
	}

	return d
}
