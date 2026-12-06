package entity

import (
	"time"

	"fifa-dataset/pkg/football"
)

type (
	// Season is the database row of the season table.
	Season struct {
		SeasonID      uint      `db:"season_id"`
		CompetitionID uint      `db:"competition_id"`
		Name          string    `db:"name"`
		Abbreviation  string    `db:"abbreviation"`
		CreatedAt     time.Time `db:"created_at"`
		UpdatedAt     time.Time `db:"updated_at"`
	}
)

// NewSeason maps the domain season to its database row.
func NewSeason(s football.Season) Season {
	return Season{
		SeasonID:      s.SeasonID,
		CompetitionID: s.CompetitionID,
		Name:          s.Name,
		Abbreviation:  s.Abbreviation,
	}
}

// TableName returns the name of the table the row is stored in.
func (s Season) TableName() string {
	return "season"
}

// ToDomain maps the database row back to its domain entity.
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
