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
		Country           Country `gorm:"foreignKey:CountryCode;references:CountryCode"`
		CreatedAt         time.Time
		UpdatedAt         time.Time
	}
)

func NewConfederation(c football.Confederation) Confederation {
	return Confederation{
		ConfederationCode: c.ConfederationCode,
		Name:              c.Name,
		Acronym:           c.Acronym,
		CountryCode:       c.CountryCode,
		Country:           Country{CountryCode: c.CountryCode},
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
