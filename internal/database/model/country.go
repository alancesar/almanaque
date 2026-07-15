package model

import (
	"fifa-dataset/pkg/football"
	"time"
)

type (
	Country struct {
		CountryCode string    `gorm:"primarykey"`
		Name        string
		Alias       string
		ISO2Code    string
		ISO3Code    string
		CreatedAt   time.Time
		UpdatedAt   time.Time
	}
)

func NewCountry(c football.Country) Country {
	return Country{
		CountryCode: c.CountryCode,
		Name:        c.Name,
		Alias:       c.Alias,
		ISO2Code:    c.ISO2Code,
		ISO3Code:    c.ISO3Code,
	}
}

func (c Country) TableName() string {
	return "country"
}

func (c Country) ToDomain() football.Country {
	return football.Country{
		CountryCode: c.CountryCode,
		Name:        c.Name,
		Alias:       c.Alias,
		ISO2Code:    c.ISO2Code,
		ISO3Code:    c.ISO3Code,
	}
}
