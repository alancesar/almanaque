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
		StartDate     time.Time `db:"start_date"`
		EndDate       time.Time `db:"end_date"`
		// ChampionTeamID is nil until the season's winner is known.
		ChampionTeamID *uint     `db:"champion_team_id"`
		CreatedAt      time.Time `db:"created_at"`
		UpdatedAt      time.Time `db:"updated_at"`
	}
)

// NewSeason maps the domain season to its database row.
func NewSeason(s football.Season) Season {
	return Season{
		SeasonID:      s.SeasonID,
		CompetitionID: s.CompetitionID,
		Name:          s.Name,
		Abbreviation:  s.Abbreviation,
		StartDate:     s.StartDate,
		EndDate:       s.EndDate,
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
		StartDate:     s.StartDate,
		EndDate:       s.EndDate,
		HostTeams:     []uint{},
		Members:       []string{},
	}
}
