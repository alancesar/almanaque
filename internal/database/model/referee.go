package model

import (
	"fifa-dataset/pkg/football"
	"time"
)

type (
	Referee struct {
		RefereeID       uint `gorm:"primarykey"`
		AssociationCode string
		Name            string
		CountryCode     string
		BirthDate       time.Time
		Role            string
		Height          uint
		Weight          uint
		CreatedAt       time.Time
		UpdatedAt       time.Time
	}
)

func NewReferee(r football.Referee) Referee {
	return Referee{
		RefereeID:       r.RefereeID,
		AssociationCode: r.AssociationCode,
		Name:            r.Name,
		CountryCode:     r.CountryCode,
		BirthDate:       r.BirthDate,
		Role:            r.Role.String(),
		Height:          r.Height,
		Weight:          r.Weight,
	}
}

func (r Referee) TableName() string {
	return "referee"
}

func (r Referee) ToDomain() football.Referee {
	return football.Referee{
		RefereeID:       r.RefereeID,
		AssociationCode: r.AssociationCode,
		Name:            r.Name,
		CountryCode:     r.CountryCode,
		BirthDate:       r.BirthDate,
		Role:            football.ParseRefereeRole(r.Role),
		Height:          r.Height,
		Weight:          r.Weight,
	}
}
