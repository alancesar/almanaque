package model

import (
	"fifa-dataset/pkg/football"
	"time"
)

type (
	City struct {
		CityID      uint `gorm:"primarykey"`
		Name        string
		CountryCode string
		CreatedAt   time.Time
		UpdatedAt   time.Time
	}
)

func (c City) TableName() string {
	return "city"
}

func NewCity(c football.City) City {
	return City{
		CityID:      c.CityID,
		Name:        c.Name,
		CountryCode: c.CountryCode,
	}
}

func (c City) ToDomain() football.City {
	return football.City{
		CityID:      c.CityID,
		Name:        c.Name,
		CountryCode: c.CountryCode,
	}
}
