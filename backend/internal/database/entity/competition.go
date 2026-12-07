package entity

import (
	"time"

	"fifa-dataset/pkg/football"
)

type (
	// Competition is the database row of the competition table.
	Competition struct {
		CompetitionID uint      `db:"competition_id"`
		Name          string    `db:"name"`
		Gender        string    `db:"gender"`
		CreatedAt     time.Time `db:"created_at"`
		UpdatedAt     time.Time `db:"updated_at"`
	}
)

// NewCompetition maps the domain competition to its database row.
func NewCompetition(c football.Competition) Competition {
	return Competition{
		CompetitionID: c.CompetitionID,
		Name:          c.Name,
		Gender:        c.Gender.String(),
	}
}

// TableName returns the name of the table the row is stored in.
func (c Competition) TableName() string {
	return "competition"
}

// ToDomain maps the database row back to its domain entity.
func (c Competition) ToDomain() football.Competition {
	return football.Competition{
		CompetitionID: c.CompetitionID,
		Name:          c.Name,
		Gender:        football.ParseGender(c.Gender),
	}
}
