package entity

import (
	"database/sql"
	"time"

	"fifa-dataset/pkg/football"
)

type (
	// Referee is the database row of the referee table.
	Referee struct {
		RefereeID       uint         `db:"referee_id"`
		AssociationCode string       `db:"association_code"`
		Name            string       `db:"name"`
		CountryCode     string       `db:"country_code"`
		BirthDate       sql.NullTime `db:"birth_date"`
		Role            string       `db:"role"`
		Height          uint         `db:"height"`
		Weight          uint         `db:"weight"`
		CreatedAt       time.Time    `db:"created_at"`
		UpdatedAt       time.Time    `db:"updated_at"`
	}
)

// NewReferee maps the domain referee to its database row.
func NewReferee(r football.Referee) Referee {
	return Referee{
		RefereeID:       r.RefereeID,
		AssociationCode: r.AssociationCode,
		Name:            r.Name,
		CountryCode:     r.CountryCode,
		BirthDate:       nullTime(r.BirthDate),
		Role:            r.Role.String(),
		Height:          r.Height,
		Weight:          r.Weight,
	}
}

// ToDomain maps the database row back to its domain entity.
func (r Referee) ToDomain() football.Referee {
	return football.Referee{
		RefereeID:       r.RefereeID,
		AssociationCode: r.AssociationCode,
		Name:            r.Name,
		CountryCode:     r.CountryCode,
		BirthDate:       r.BirthDate.Time,
		Role:            football.ParseRefereeRole(r.Role),
		Height:          r.Height,
		Weight:          r.Weight,
	}
}
