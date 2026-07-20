package model

import (
	"fifa-dataset/pkg/football"
	"time"
)

type (
	Stage struct {
		StageID       uint `gorm:"primarykey"`
		SeasonID      uint
		Season        Season `gorm:"foreignKey:SeasonID;references:SeasonID"`
		CompetitionID uint
		Competition   Competition `gorm:"foreignKey:CompetitionID;references:CompetitionID"`
		Name          string
		StartDate     time.Time
		EndDate       time.Time
		Type          string
		Order         uint
		CreatedAt     time.Time
		UpdatedAt     time.Time
	}
)

func NewStage(s football.Stage) Stage {
	return Stage{
		StageID:       s.StageID,
		SeasonID:      s.SeasonID,
		Season:        Season{SeasonID: s.SeasonID},
		CompetitionID: s.CompetitionID,
		Competition:   Competition{CompetitionID: s.CompetitionID},
		Name:          s.Name,
		StartDate:     s.StartDate,
		EndDate:       s.EndDate,
		Type:          s.Type.String(),
		Order:         s.Order,
	}
}

func (s Stage) TableName() string {
	return "stage"
}

func (s Stage) ToDomain() football.Stage {
	return football.Stage{
		StageID:       s.StageID,
		SeasonID:      s.SeasonID,
		Name:          s.Name,
		CompetitionID: s.CompetitionID,
		StartDate:     s.StartDate,
		EndDate:       s.EndDate,
		Type:          football.ParseStageType(s.Type),
		Order:         s.Order,
	}
}
