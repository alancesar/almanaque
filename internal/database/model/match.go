package model

import (
	"fifa-dataset/pkg/football"
	"time"
)

type (
	Match struct {
		MatchID                  uint `gorm:"primarykey"`
		CompetitionID            uint
		Competition              Competition `gorm:"foreignKey:CompetitionID;references:CompetitionID"`
		SeasonID                 uint
		Season                   Season `gorm:"foreignKey:SeasonID;references:SeasonID"`
		StageID                  uint
		Stage                    Stage `gorm:"foreignKey:StageID;references:StageID"`
		GroupID                  *uint
		Group                    *Group `gorm:"foreignKey:GroupID;references:GroupID"`
		Attendance               uint
		Date                     time.Time
		LocalDate                time.Time
		HomeTeamID               uint
		HomeTeam                 Team `gorm:"foreignKey:HomeTeamID;references:TeamID"`
		HomeTeamTactics          *string
		AwayTeamID               uint
		AwayTeam                 Team `gorm:"foreignKey:AwayTeamID;references:TeamID"`
		AwayTeamTactics          *string
		RegularScoreHome         uint
		RegularScoreAway         uint
		PenaltyShootoutScoreHome *uint
		PenaltyShootoutScoreAway *uint
		StadiumID                uint
		Stadium                  Stadium `gorm:"foreignKey:StadiumID;references:StadiumID"`
		MatchTime                *string
		WinnerID                 *uint
		WinnerTeam               *Team `gorm:"foreignKey:WinnerID;references:TeamID"`
		PlaceHolderHome          *string
		PlaceHolderAway          *string
		MatchStatus              uint
		ResultType               uint
		MatchNumber              uint
		CreatedAt                time.Time
		UpdatedAt                time.Time
	}
)

func NewMatch(m football.Match) Match {
	db := Match{
		MatchID:       m.MatchID,
		CompetitionID: m.CompetitionID,
		Competition: Competition{
			CompetitionID: m.CompetitionID,
		},
		SeasonID: m.SeasonID,
		Season: Season{
			SeasonID: m.SeasonID,
		},
		StageID: m.StageID,
		Stage: Stage{
			StageID: m.StageID,
		},
		Attendance: m.Attendance,
		Date:       m.Date,
		LocalDate:  m.LocalDate,
		HomeTeamID: m.HomeTeam.GetTeamID(),
		HomeTeam: Team{
			TeamID: m.HomeTeam.GetTeamID(),
		},
		AwayTeamID: m.AwayTeam.GetTeamID(),
		AwayTeam: Team{
			TeamID: m.AwayTeam.GetTeamID(),
		},
		RegularScoreHome: m.RegularScore.Home,
		RegularScoreAway: m.RegularScore.Away,
		StadiumID:        m.Stadium.StadiumID,
		Stadium:          NewStadium(m.Stadium),
		MatchStatus:      uint(m.MatchStatus),
		ResultType:       uint(m.ResultType),
		MatchNumber:      m.MatchNumber,
	}

	if m.MatchTime != "" {
		db.MatchTime = &m.MatchTime
	}

	if m.HomeTeam.Tactics != "" {
		db.HomeTeamTactics = &m.HomeTeam.Tactics
	}

	if m.AwayTeam.Tactics != "" {
		db.AwayTeamTactics = &m.AwayTeam.Tactics
	}

	if m.PlaceHolderHome != "" {
		db.PlaceHolderHome = &m.PlaceHolderHome
	}

	if m.PlaceHolderAway != "" {
		db.PlaceHolderAway = &m.PlaceHolderAway
	}

	if m.PenaltyShootoutScore != nil {
		db.PenaltyShootoutScoreHome = new(m.PenaltyShootoutScore.Home)
		db.PenaltyShootoutScoreAway = new(m.PenaltyShootoutScore.Away)
	}

	if m.GroupID != nil {
		db.GroupID = m.GroupID
		db.Group = &Group{
			GroupID: *m.GroupID,
		}
	}

	if m.WinnerID != nil {
		db.WinnerID = m.WinnerID
		db.WinnerTeam = &Team{
			TeamID: *m.WinnerID,
		}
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
			Team: football.Team{
				TeamID: m.HomeTeam.TeamID,
			},
		},
		AwayTeam: football.MatchTeam{
			Team: football.Team{
				TeamID: m.AwayTeamID,
			},
		},
		RegularScore: football.Score{
			Home: m.RegularScoreHome,
			Away: m.RegularScoreAway,
		},
		Stadium: football.Stadium{
			StadiumID: m.StadiumID,
			Name:      m.Stadium.Name,
			CityID:    m.Stadium.CityID,
		},
		WinnerID:    m.WinnerID,
		MatchStatus: football.MatchStatus(m.MatchStatus),
		ResultType:  football.ResultType(m.ResultType),
		MatchNumber: m.MatchNumber,
	}

	if m.MatchTime != nil {
		d.MatchTime = *m.MatchTime
	}

	if m.PenaltyShootoutScoreHome != nil && m.PenaltyShootoutScoreAway != nil {
		d.PenaltyShootoutScore = &football.Score{
			Home: *m.PenaltyShootoutScoreHome,
			Away: *m.PenaltyShootoutScoreAway,
		}
	}

	if m.HomeTeamTactics != nil {
		d.HomeTeam.Tactics = *m.HomeTeamTactics
	}

	if m.AwayTeamTactics != nil {
		d.AwayTeam.Tactics = *m.AwayTeamTactics
	}

	if m.PlaceHolderHome != nil {
		d.PlaceHolderHome = *m.PlaceHolderHome
	}

	if m.PlaceHolderAway != nil {
		d.PlaceHolderAway = *m.PlaceHolderAway
	}

	return d
}
