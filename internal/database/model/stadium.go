package model

import (
	"fifa-dataset/pkg/football"
	"time"
)

type (
	Stadium struct {
		StadiumID uint `gorm:"primarykey"`
		Name      string
		CityID    uint
		City      City `gorm:"foreignKey:CityID;references:CityID"`
		CreatedAt time.Time
		UpdatedAt time.Time
	}
)

func NewStadium(s football.Stadium) Stadium {
	return Stadium{
		StadiumID: s.StadiumID,
		Name:      s.Name,
		CityID:    s.CityID,
		City: City{
			CityID: s.CityID,
		},
	}
}

func (s Stadium) TableName() string {
	return "stadium"
}

func (s Stadium) ToDomain() football.Stadium {
	return football.Stadium{
		StadiumID: s.StadiumID,
		Name:      s.Name,
		CityID:    s.CityID,
	}
}
