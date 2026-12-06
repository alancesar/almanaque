package entity

import (
	"time"

	"fifa-dataset/pkg/football"
)

type (
	Confederation struct {
		ConfederationCode string    `db:"confederation_code"`
		Name              string    `db:"name"`
		Acronym           string    `db:"acronym"`
		CountryCode       string    `db:"country_code"`
		CreatedAt         time.Time `db:"created_at"`
		UpdatedAt         time.Time `db:"updated_at"`
	}
)

func NewConfederation(c football.Confederation) Confederation {
	return Confederation{
		ConfederationCode: c.ConfederationCode,
		Name:              c.Name,
		Acronym:           c.Acronym,
		CountryCode:       c.CountryCode,
	}
}

func (c Confederation) TableName() string {
	return "confederation"
}

func (c Confederation) ToDomain() football.Confederation {
	return football.Confederation{
		ConfederationCode: c.ConfederationCode,
		Name:              c.Name,
		Acronym:           c.Acronym,
		CountryCode:       c.CountryCode,
	}
}
