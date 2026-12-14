package entity

import (
	"database/sql"

	"almanaque/pkg/football"
)

type (
	// Coach is the database row of the coach table: one coach of one team in one
	// season.
	Coach struct {
		SeasonID    uint         `db:"season_id"`
		TeamID      uint         `db:"team_id"`
		CoachID     uint         `db:"coach_id"`
		Name        string       `db:"name"`
		BirthDate   sql.NullTime `db:"birth_date"`
		CountryCode string       `db:"country_code"`
		Role        string       `db:"role"`
		JoinDate    sql.NullTime `db:"join_date"`
		Timestamps
	}
)

// NewCoach maps the domain coach to its database row.
func NewCoach(c football.Coach) Coach {
	return Coach{
		SeasonID:    c.SeasonID,
		TeamID:      c.TeamID,
		CoachID:     c.CoachID,
		Name:        c.Name,
		BirthDate:   nullTime(c.BirthDate),
		CountryCode: c.CountryCode,
		Role:        c.Role.String(),
		JoinDate:    nullTime(c.JoinDate),
	}
}

// ToDomain maps the database row back to its domain entity.
func (c Coach) ToDomain() football.Coach {
	return football.Coach{
		CoachID:     c.CoachID,
		SeasonID:    c.SeasonID,
		TeamID:      c.TeamID,
		Name:        c.Name,
		BirthDate:   c.BirthDate.Time,
		CountryCode: c.CountryCode,
		Role:        football.ParseCoachRole(c.Role),
		JoinDate:    c.JoinDate.Time,
	}
}
