package entity

import (
	"time"

	"fifa-dataset/pkg/football"
)

type (
	Season struct {
		SeasonID      uint      `db:"season_id"`
		CompetitionID uint      `db:"competition_id"`
		Name          string    `db:"name"`
		Abbreviation  string    `db:"abbreviation"`
		CreatedAt     time.Time `db:"created_at"`
		UpdatedAt     time.Time `db:"updated_at"`
	}
)

func NewSeason(s football.Season) Season {
	return Season{
		SeasonID:      s.SeasonID,
		CompetitionID: s.CompetitionID,
		Name:          s.Name,
		Abbreviation:  s.Abbreviation,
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
