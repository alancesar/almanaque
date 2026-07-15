package model

import (
	"fifa-dataset/pkg/football"
	"time"
)

type (
	Match struct {
		MatchID                    uint      `gorm:"primarykey"`
		CompetitionID              uint
		SeasonID                   uint
		StageID                    uint
		GroupID                    *uint
		Attendance                 uint
		Date                       time.Time
		LocalDate                  time.Time
		HomeTeamID                 uint
		HomeTeamTactics            string
		AwayTeamID                 uint
		AwayTeamTactics            string
		RegularScoreHome           uint
		RegularScoreAway           uint
		PenaltyShootoutScoreHome   *uint
		PenaltyShootoutScoreAway   *uint
		StadiumID                  uint
		MatchTime                  string
		Winner                     *uint
		PlaceHolderHome            string
		PlaceHolderAway            string
		MatchStatus                uint
		ResultType                 uint
		MatchNumber                uint
		CreatedAt                  time.Time
		UpdatedAt                  time.Time
	}
)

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
		HomeTeamTactics:  m.HomeTeam.Tactics,
		AwayTeamID:       m.AwayTeam.TeamID,
		AwayTeamTactics:  m.AwayTeam.Tactics,
		RegularScoreHome: m.RegularScore.Home,
		RegularScoreAway: m.RegularScore.Away,
		StadiumID:        m.Stadium.StadiumID,
		MatchTime:        m.MatchTime,
		Winner:           m.Winner,
		PlaceHolderHome:  m.PlaceHolderHome,
		PlaceHolderAway:  m.PlaceHolderAway,
		MatchStatus:      uint(m.MatchStatus),
		ResultType:       uint(m.ResultType),
		MatchNumber:      m.MatchNumber,
	}
	if m.PenaltyShootoutScore != nil {
		home := m.PenaltyShootoutScore.Home
		away := m.PenaltyShootoutScore.Away
		db.PenaltyShootoutScoreHome = &home
		db.PenaltyShootoutScoreAway = &away
	}
	return db
}

func (m Match) TableName() string {
	return "match"
}

func (m Match) ToDomain() football.Match {
	d := football.Match{
		MatchID:       m.MatchID,
		CompetitionID: m.CompetitionID,
		SeasonID:      m.SeasonID,
		StageID:       m.StageID,
		GroupID:       m.GroupID,
		Attendance:    m.Attendance,
		Date:          m.Date,
		LocalDate:     m.LocalDate,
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
		MatchTime:      m.MatchTime,
		Winner:         m.Winner,
		PlaceHolderHome: m.PlaceHolderHome,
		PlaceHolderAway: m.PlaceHolderAway,
		MatchStatus:    football.MatchStatus(m.MatchStatus),
		ResultType:     football.ResultType(m.ResultType),
		MatchNumber:    m.MatchNumber,
	}
	if m.PenaltyShootoutScoreHome != nil && m.PenaltyShootoutScoreAway != nil {
		d.PenaltyShootoutScore = &football.Score{
			Home: *m.PenaltyShootoutScoreHome,
			Away: *m.PenaltyShootoutScoreAway,
		}
	}
	return d
}
