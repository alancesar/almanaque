package entity

import (
	"time"

	"fifa-dataset/pkg/football"
)

type (
	Competition struct {
		CompetitionID uint      `db:"competition_id"`
		Name          string    `db:"name"`
		Gender        string    `db:"gender"`
		CreatedAt     time.Time `db:"created_at"`
		UpdatedAt     time.Time `db:"updated_at"`
	}
)

func NewCompetition(c football.Competition) Competition {
	return Competition{
		CompetitionID: c.CompetitionID,
		Name:          c.Name,
		Gender:        c.Gender.String(),
	}
}

func (c Competition) TableName() string {
	return "competition"
}

func (c Competition) ToDomain() football.Competition {
	return football.Competition{
		CompetitionID: c.CompetitionID,
		Name:          c.Name,
		Gender:        football.ParseGender(c.Gender),
	}
}
