package entity

import (
	"time"

	"fifa-dataset/pkg/football"
)

type (
	City struct {
		CityID      uint      `db:"city_id"`
		Name        string    `db:"name"`
		CountryCode string    `db:"country_code"`
		CreatedAt   time.Time `db:"created_at"`
		UpdatedAt   time.Time `db:"updated_at"`
	}
)

func NewCity(c football.City) City {
	return City{
		CityID:      c.CityID,
		Name:        c.Name,
		CountryCode: c.CountryCode,
	}
}

func (c City) TableName() string {
	return "city"
}

func (c City) ToDomain() football.City {
	return football.City{
		CityID:      c.CityID,
		Name:        c.Name,
		CountryCode: c.CountryCode,
	}
}
