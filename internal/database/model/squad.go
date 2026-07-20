package model

import "fifa-dataset/pkg/football"

type (
	SquadPlayer struct {
		TeamID    uint   `gorm:"primarykey"`
		Team      Team   `gorm:"foreignKey:TeamID;references:TeamID"`
		PlayerID  uint   `gorm:"primarykey"`
		Player    Player `gorm:"foreignKey:PlayerID;references:PlayerID"`
		SeasonID  uint   `gorm:"primarykey"`
		Season    Season `gorm:"foreignKey:SeasonID;references:SeasonID"`
		JerseyNum *uint
		Position  string
	}
)

func NewSquadPlayer(s football.SquadPlayer) SquadPlayer {
	return SquadPlayer{
		PlayerID:  s.PlayerID,
		Player:    Player{PlayerID: s.PlayerID},
		TeamID:    s.TeamID,
		Team:      Team{TeamID: s.TeamID},
		SeasonID:  s.SeasonID,
		Season:    Season{SeasonID: s.SeasonID},
		JerseyNum: s.JerseyNum,
		Position:  s.Position.String(),
	}
}

func (s SquadPlayer) TableName() string {
	return "squad_player"
}

func (s SquadPlayer) ToDomain() football.SquadPlayer {
	return football.SquadPlayer{
		Player: football.Player{
			PlayerID: s.PlayerID,
		},
		TeamID:    s.TeamID,
		SeasonID:  s.SeasonID,
		JerseyNum: s.JerseyNum,
		Position:  football.ParsePlayerPosition(s.Position),
	}
}
