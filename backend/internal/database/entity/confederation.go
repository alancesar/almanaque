package entity

import (
	"time"

	"fifa-dataset/pkg/football"
)

type (
	// Confederation is the database row of the confederation table.
	Confederation struct {
		ConfederationCode string    `db:"confederation_code"`
		Name              string    `db:"name"`
		Acronym           string    `db:"acronym"`
		CountryCode       string    `db:"country_code"`
		CreatedAt         time.Time `db:"created_at"`
		UpdatedAt         time.Time `db:"updated_at"`
	}
)

// NewConfederation maps the domain confederation to its database row.
func NewConfederation(c football.Confederation) Confederation {
	return Confederation{
		ConfederationCode: c.ConfederationCode,
		Name:              c.Name,
		Acronym:           c.Acronym,
		CountryCode:       c.CountryCode,
	}
}

// TableName returns the name of the table the row is stored in.
func (c Confederation) TableName() string {
	return "confederation"
}

// ToDomain maps the database row back to its domain entity.
func (c Confederation) ToDomain() football.Confederation {
	return football.Confederation{
		ConfederationCode: c.ConfederationCode,
		Name:              c.Name,
		Acronym:           c.Acronym,
		CountryCode:       c.CountryCode,
	}
}
