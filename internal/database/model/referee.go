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
		Role            uint
		Height          uint
		Weight          uint
		CreatedAt       time.Time
		UpdatedAt       time.Time
	}
)

func (r Referee) TableName() string {
	return "referee"
}

func NewReferee(r football.Referee) Referee {
	return Referee{
		RefereeID:       r.RefereeID,
		AssociationCode: r.AssociationCode,
		Name:            r.Name,
		CountryCode:     r.CountryCode,
		BirthDate:       r.BirthDate,
		Role:            uint(r.Role),
		Height:          r.Height,
		Weight:          r.Weight,
	}
}

func (r Referee) ToDomain() football.Referee {
	return football.Referee{
		RefereeID:       r.RefereeID,
		AssociationCode: r.AssociationCode,
		Name:            r.Name,
		CountryCode:     r.CountryCode,
		BirthDate:       r.BirthDate,
		Role:            football.RefereeRole(r.Role),
		Height:          r.Height,
		Weight:          r.Weight,
	}
}
