package entity

import (
	"time"

	"fifa-dataset/pkg/football"
)

type (
	Stadium struct {
		StadiumID uint      `db:"stadium_id"`
		Name      string    `db:"name"`
		CityID    uint      `db:"city_id"`
		CreatedAt time.Time `db:"created_at"`
		UpdatedAt time.Time `db:"updated_at"`
	}
)

func NewStadium(s football.Stadium) Stadium {
	return Stadium{
		StadiumID: s.StadiumID,
		Name:      s.Name,
		CityID:    s.CityID,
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
