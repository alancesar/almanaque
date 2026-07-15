package model

import (
	"fifa-dataset/pkg/football"
	"time"
)

type (
	Confederation struct {
		ConfederationCode string `gorm:"primarykey"`
		Name              string
		Acronym           string
		CountryCode       string
		CreatedAt         time.Time
		UpdatedAt         time.Time
	}
)

func (c Confederation) TableName() string {
	return "confederation"
}

func NewConfederation(c football.Confederation) Confederation {
	return Confederation{
		ConfederationCode: c.ConfederationCode,
		Name:              c.Name,
		Acronym:           c.Acronym,
		CountryCode:       c.CountryCode,
	}
}

func (c Confederation) ToDomain() football.Confederation {
	return football.Confederation{
		ConfederationCode: c.ConfederationCode,
		Name:              c.Name,
		Acronym:           c.Acronym,
		CountryCode:       c.CountryCode,
	}
}
