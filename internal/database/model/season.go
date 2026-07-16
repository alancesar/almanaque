package model

import (
	"fifa-dataset/pkg/football"
	"time"
)

type (
	Season struct {
		SeasonID      uint `gorm:"primarykey"`
		CompetitionID uint
		Competition   Competition `gorm:"foreignKey:CompetitionID;references:CompetitionID"`
		Name          string
		Abbreviation  string
		CreatedAt     time.Time
		UpdatedAt     time.Time
	}
)

func NewSeason(s football.Season) Season {
	return Season{
		SeasonID:      s.SeasonID,
		CompetitionID: s.CompetitionID,
		Competition: Competition{
			CompetitionID: s.CompetitionID,
		},
		Name:         s.Name,
		Abbreviation: s.Abbreviation,
	}
}

func (s Season) TableName() string {
	return "season"
}

func (s Season) ToDomain() football.Season {
	return football.Season{
		SeasonID:      s.SeasonID,
		CompetitionID: s.CompetitionID,
		Name:          s.Name,
		Abbreviation:  s.Abbreviation,
		HostTeams:     []uint{},
		Members:       []string{},
	}
}
