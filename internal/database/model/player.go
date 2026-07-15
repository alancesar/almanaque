package model

import (
	"fifa-dataset/pkg/football"
	"time"
)

type (
	Player struct {
		PlayerID  uint `gorm:"primarykey"`
		Name      string
		ShortName string
		BirthDate time.Time
		Weight    float32
		Height    float32
		CreatedAt time.Time
		UpdatedAt time.Time
	}
)

func NewPlayer(p football.Player) Player {
	return Player{
		PlayerID:  p.PlayerID,
		Name:      p.Name,
		ShortName: p.ShortName,
		BirthDate: p.BirthDate,
		Weight:    p.Weight,
		Height:    p.Height,
	}
}

func (p Player) TableName() string {
	return "player"
}

func (p Player) ToDomain() football.Player {
	return football.Player{
		PlayerID:  p.PlayerID,
		Name:      p.Name,
		ShortName: p.ShortName,
		BirthDate: p.BirthDate,
		Weight:    p.Weight,
		Height:    p.Height,
	}
}
