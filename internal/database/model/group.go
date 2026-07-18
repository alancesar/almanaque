package model

import (
	"fifa-dataset/pkg/football"
	"time"
)

type (
	Group struct {
		GroupID       uint `gorm:"primarykey"`
		SeasonID      uint
		Season        Season `gorm:"foreignKey:SeasonID;references:SeasonID"`
		CompetitionID uint
		Competition   Competition `gorm:"foreignKey:CompetitionID;references:CompetitionID"`
		StageID       uint
		Stage         Stage `gorm:"foreignKey:StageID;references:StageID"`
		Name          string
		StartDate     time.Time
		EndDate       time.Time
		Order         uint
		CreatedAt     time.Time
		UpdatedAt     time.Time
	}
)

func NewGroup(g football.Group) Group {
	return Group{
		GroupID:       g.GroupID,
		SeasonID:      g.SeasonID,
		Season:        Season{SeasonID: g.SeasonID},
		CompetitionID: g.CompetitionID,
		Competition:   Competition{CompetitionID: g.CompetitionID},
		StageID:       g.StageID,
		Stage:         Stage{StageID: g.StageID},
		Name:          g.Name,
		StartDate:     g.StartDate,
		EndDate:       g.EndDate,
		Order:         g.Order,
	}
}

func (g Group) TableName() string {
	return "group"
}

func (g Group) ToDomain() football.Group {
	return football.Group{
		GroupID:       g.GroupID,
		SeasonID:      g.SeasonID,
		CompetitionID: g.CompetitionID,
		StageID:       g.StageID,
		Name:          g.Name,
		StartDate:     g.StartDate,
		EndDate:       g.EndDate,
		Order:         g.Order,
	}
}
