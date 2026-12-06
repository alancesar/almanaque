package entity

import (
	"time"

	"fifa-dataset/pkg/football"
)

type (
	// Country is the database row of the country table.
	Country struct {
		CountryCode string    `db:"country_code"`
		Name        string    `db:"name"`
		Alias       string    `db:"alias"`
		ISO2Code    string    `db:"iso2_code"`
		ISO3Code    string    `db:"iso3_code"`
		CreatedAt   time.Time `db:"created_at"`
		UpdatedAt   time.Time `db:"updated_at"`
	}
)

// NewCountry maps the domain country to its database row.
func NewCountry(c football.Country) Country {
	return Country{
		CountryCode: c.CountryCode,
		Name:        c.Name,
		Alias:       c.Alias,
		ISO2Code:    c.ISO2Code,
		ISO3Code:    c.ISO3Code,
	}
}

// TableName returns the name of the table the row is stored in.
func (c Country) TableName() string {
	return "country"
}

// ToDomain maps the database row back to its domain entity.
func (c Country) ToDomain() football.Country {
	return football.Country{
		CountryCode: c.CountryCode,
		Name:        c.Name,
		Alias:       c.Alias,
		ISO2Code:    c.ISO2Code,
		ISO3Code:    c.ISO3Code,
	}
}
