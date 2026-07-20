package model

import (
	"fifa-dataset/pkg/football"
	"time"
)

type (
	MatchEvent struct {
		EventID           uint  `gorm:"primarykey"`
		MatchID           uint  `gorm:"primarykey"`
		Match             Match `gorm:"foreignKey:MatchID;references:MatchID"`
		CompetitionID     uint
		Competition       Competition `gorm:"foreignKey:CompetitionID;references:CompetitionID"`
		SeasonID          uint
		Season            Season `gorm:"foreignKey:SeasonID;references:SeasonID"`
		StageID           uint
		Stage             Stage `gorm:"foreignKey:StageID;references:StageID"`
		GroupID           *uint
		Group             *Group `gorm:"foreignKey:GroupID;references:GroupID"`
		Order             uint   `gorm:"column:sequence"`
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
		Period            string
		Type              string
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

func NewMatchEvent(timeline football.MatchTimeline, e football.MatchEvent) MatchEvent {
	db := MatchEvent{
		EventID:          e.EventID,
		MatchID:          timeline.MatchID,
		Match:            Match{MatchID: timeline.MatchID},
		CompetitionID:    timeline.CompetitionID,
		Competition:      Competition{CompetitionID: timeline.CompetitionID},
		SeasonID:         timeline.SeasonID,
		Season:           Season{SeasonID: timeline.SeasonID},
		StageID:          timeline.StageID,
		Stage:            Stage{StageID: timeline.StageID},
		Order:            e.Order,
		Timestamp:        e.Timestamp,
		Minute:           e.Minute,
		Period:           e.Period.String(),
		Type:             e.Type.String(),
		ScoreHome:        e.Score.Home,
		ScoreAway:        e.Score.Away,
		PenaltyScoreHome: e.PenaltyScore.Home,
		PenaltyScoreAway: e.PenaltyScore.Away,
		Description:      e.Description,
	}

	if timeline.GroupID != nil {
		db.GroupID = timeline.GroupID
		db.Group = &Group{
			GroupID: *timeline.GroupID,
		}
	}

	if e.Team != nil {
		db.TeamID = &e.Team.TeamID
		db.Team = &Team{
			TeamID: e.Team.TeamID,
		}
	}

	if e.Player != nil {
		db.PlayerID = &e.Player.PlayerID
		db.Player = &Player{
			PlayerID: e.Player.PlayerID,
		}
	}

	if e.SecondaryTeam != nil {
		db.SecondaryTeamID = &e.SecondaryTeam.TeamID
		db.SecondaryTeam = &Team{
			TeamID: e.SecondaryTeam.TeamID,
		}
	}

	if e.SecondaryPlayer != nil {
		db.SecondaryPlayerID = &e.SecondaryPlayer.PlayerID
		db.SecondaryPlayer = &Player{
			PlayerID: e.SecondaryPlayer.PlayerID,
		}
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
	return "match_timeline"
}

func (e MatchEvent) ToDomain() football.MatchEvent {
	d := football.MatchEvent{
		EventID:   e.EventID,
		Order:     e.Order,
		Timestamp: e.Timestamp,
		Minute:    e.Minute,
		Period:    football.ParseMatchPeriod(e.Period),
		Type:      football.ParseEventType(e.Type),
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

	switch {
	case e.Team != nil:
		team := e.Team.ToDomain()
		d.Team = &team
	case e.TeamID != nil:
		d.Team = &football.Team{TeamID: *e.TeamID}
	}

	switch {
	case e.Player != nil:
		player := e.Player.ToDomain()
		d.Player = &player
	case e.PlayerID != nil:
		d.Player = &football.Player{PlayerID: *e.PlayerID}
	}

	switch {
	case e.SecondaryTeam != nil:
		team := e.SecondaryTeam.ToDomain()
		d.SecondaryTeam = &team
	case e.SecondaryTeamID != nil:
		d.SecondaryTeam = &football.Team{TeamID: *e.SecondaryTeamID}
	}

	switch {
	case e.SecondaryPlayer != nil:
		player := e.SecondaryPlayer.ToDomain()
		d.SecondaryPlayer = &player
	case e.SecondaryPlayerID != nil:
		d.SecondaryPlayer = &football.Player{PlayerID: *e.SecondaryPlayerID}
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
