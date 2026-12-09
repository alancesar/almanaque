package entity

import (
	"database/sql"
	"time"

	"fifa-dataset/pkg/football"
)

type (
	// Season is the database row of the season table.
	Season struct {
		SeasonID      uint         `db:"season_id"`
		CompetitionID uint         `db:"competition_id"`
		Name          string       `db:"name"`
		Abbreviation  string       `db:"abbreviation"`
		StartDate     sql.NullTime `db:"start_date"`
		EndDate       sql.NullTime `db:"end_date"`
		// ChampionTeamID is invalid until the season's winner is known.
		ChampionTeamID sql.NullInt64 `db:"champion_team_id"`
		CreatedAt      time.Time     `db:"created_at"`
		UpdatedAt      time.Time     `db:"updated_at"`
	}
)

// NewSeason maps the domain season to its database row.
func NewSeason(s football.Season) Season {
	return Season{
		SeasonID:      s.SeasonID,
		CompetitionID: s.CompetitionID,
		Name:          s.Name,
		Abbreviation:  s.Abbreviation,
		StartDate:     nullTime(s.StartDate),
		EndDate:       nullTime(s.EndDate),
	}
}

// ToDomain maps the database row back to its domain entity.
func (s Season) ToDomain() football.Season {
	return football.Season{
		SeasonID:      s.SeasonID,
		CompetitionID: s.CompetitionID,
		Name:          s.Name,
		Abbreviation:  s.Abbreviation,
		StartDate:     s.StartDate.Time,
		EndDate:       s.EndDate.Time,
		HostTeams:     []uint{},
		Members:       []string{},
	}
}
