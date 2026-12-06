package entity

import (
	"time"

	"fifa-dataset/pkg/football"
)

type (
	// City is the database row of the city table.
	City struct {
		CityID      uint      `db:"city_id"`
		Name        string    `db:"name"`
		CountryCode string    `db:"country_code"`
		CreatedAt   time.Time `db:"created_at"`
		UpdatedAt   time.Time `db:"updated_at"`
	}
)

// NewCity maps the domain city to its database row.
func NewCity(c football.City) City {
	return City{
		CityID:      c.CityID,
		Name:        c.Name,
		CountryCode: c.CountryCode,
	}
}

// TableName returns the name of the table the row is stored in.
func (c City) TableName() string {
	return "city"
}

// ToDomain maps the database row back to its domain entity.
func (c City) ToDomain() football.City {
	return football.City{
		CityID:      c.CityID,
		Name:        c.Name,
		CountryCode: c.CountryCode,
	}
}
