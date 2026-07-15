package model

import (
	"fifa-dataset/pkg/football"
	"time"
)

type (
	Competition struct {
		CompetitionID uint `gorm:"primarykey"`
		Name          string
		Gender        uint
		CreatedAt     time.Time
		UpdatedAt     time.Time
	}
)

func NewCompetition(c football.Competition) Competition {
	return Competition{
		CompetitionID: c.CompetitionID,
		Name:          c.Name,
		Gender:        uint(c.Gender),
	}
}

func (c Competition) TableName() string {
	return "competition"
}

func (c Competition) ToDomain() football.Competition {
	return football.Competition{
		CompetitionID: c.CompetitionID,
		Name:          c.Name,
		Gender:        football.Gender(c.Gender),
	}
}
