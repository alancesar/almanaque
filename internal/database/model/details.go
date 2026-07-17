package model

import (
	"fifa-dataset/pkg/football"
	"time"
)

type (
	MatchEvent struct {
		MatchID           uint  `gorm:"primarykey"`
		Match             Match `gorm:"foreignKey:MatchID;references:MatchID"`
		EventID           uint  `gorm:"primarykey"`
		Order             uint  `gorm:"column:sequence"`
		TeamID            *uint
		Team              *Team `gorm:"foreignKey:TeamID;references:TeamID"`
		PlayerID          *uint
		Player            *Player `gorm:"foreignKey:PlayerID;references:PlayerID"`
		SecondaryTeamID   *uint
		SecondaryTeam     *Team `gorm:"foreignKey:SecondaryTeamID;references:TeamID"`
		SecondaryPlayerID *uint
		SecondaryPlayer   *Player `gorm:"foreignKey:SecondaryPlayerID;references:PlayerID"`
		Timestamp         time.Time
		Minute            string
		Period            uint
		Type              uint
		ScoreHome         uint
		ScoreAway         uint
		PenaltyScoreHome  uint
		PenaltyScoreAway  uint
		Description       *string
		PositionX         *float64
		PositionY         *float64
		GoalPositionY     *float64
		GoalPositionZ     *float64
		CreatedAt         time.Time
		UpdatedAt         time.Time
	}
)

func NewMatchEvent(matchID uint, e football.MatchEvent) MatchEvent {
	db := MatchEvent{
		MatchID: matchID,
		Match: Match{
			MatchID: matchID,
		},
		EventID:          e.EventID,
		Order:            e.Order,
		Timestamp:        e.Timestamp,
		Minute:           e.Minute,
		Period:           uint(e.Period),
		Type:             uint(e.Type),
		ScoreHome:        e.Score.Home,
		ScoreAway:        e.Score.Away,
		PenaltyScoreHome: e.PenaltyScore.Home,
		PenaltyScoreAway: e.PenaltyScore.Away,
		Description:      e.Description,
	}

	if e.TeamID != nil {
		db.TeamID = e.TeamID
		db.Team = &Team{TeamID: *e.TeamID}
	}

	if e.PlayerID != nil {
		db.PlayerID = e.PlayerID
		db.Player = &Player{PlayerID: *e.PlayerID}
	}

	if e.SecondaryTeamID != nil {
		db.SecondaryTeamID = e.SecondaryTeamID
		db.SecondaryTeam = &Team{TeamID: *e.SecondaryTeamID}
	}

	if e.SecondaryPlayerID != nil {
		db.SecondaryPlayerID = e.SecondaryPlayerID
		db.SecondaryPlayer = &Player{PlayerID: *e.SecondaryPlayerID}
	}

	if e.Position != nil {
		db.PositionX = &e.Position.X
		db.PositionY = &e.Position.Y
	}

	if e.GoalPosition != nil {
		db.GoalPositionY = &e.GoalPosition.Y
		db.GoalPositionZ = &e.GoalPosition.Z
	}

	return db
}

func (e MatchEvent) TableName() string {
	return "match_event"
}

func (e MatchEvent) ToDomain() football.MatchEvent {
	d := football.MatchEvent{
		EventID:           e.EventID,
		Order:             e.Order,
		TeamID:            e.TeamID,
		PlayerID:          e.PlayerID,
		SecondaryTeamID:   e.SecondaryTeamID,
		SecondaryPlayerID: e.SecondaryPlayerID,
		Timestamp:         e.Timestamp,
		Minute:            e.Minute,
		Period:            football.MatchPeriod(e.Period),
		Type:              football.EventType(e.Type),
		Score: football.Score{
			Home: e.ScoreHome,
			Away: e.ScoreAway,
		},
		PenaltyScore: football.Score{
			Home: e.PenaltyScoreHome,
			Away: e.PenaltyScoreAway,
		},
		Description: e.Description,
	}

	if e.PositionX != nil && e.PositionY != nil {
		d.Position = &football.PitchPosition{
			X: *e.PositionX,
			Y: *e.PositionY,
		}
	}

	if e.GoalPositionY != nil && e.GoalPositionZ != nil {
		d.GoalPosition = &football.GoalPosition{
			Y: *e.GoalPositionY,
			Z: *e.GoalPositionZ,
		}
	}

	return d
}
