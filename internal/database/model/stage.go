package model

import (
	"fifa-dataset/pkg/football"
	"time"
)

type (
	Stage struct {
		StageID       uint `gorm:"primarykey"`
		SeasonID      uint
		Name          string
		CompetitionID uint
		StartDate     time.Time
		EndDate       time.Time
		Type          uint
		Order         uint
		CreatedAt     time.Time
		UpdatedAt     time.Time
	}
)

func (s Stage) TableName() string {
	return "stage"
}

func NewStage(s football.Stage) Stage {
	return Stage{
		StageID:       s.StageID,
		SeasonID:      s.SeasonID,
		Name:          s.Name,
		CompetitionID: s.CompetitionID,
		StartDate:     s.StartDate,
		EndDate:       s.EndDate,
		Type:          uint(s.Type),
		Order:         s.Order,
	}
}

func (s Stage) ToDomain() football.Stage {
	return football.Stage{
		StageID:       s.StageID,
		SeasonID:      s.SeasonID,
		Name:          s.Name,
		CompetitionID: s.CompetitionID,
		StartDate:     s.StartDate,
		EndDate:       s.EndDate,
		Type:          football.StageType(s.Type),
		Order:         s.Order,
	}
}
