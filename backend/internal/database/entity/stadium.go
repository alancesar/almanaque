package entity

import (
	"time"

	"fifa-dataset/pkg/football"
)

type (
	// Stadium is the database row of the stadium table.
	Stadium struct {
		StadiumID uint      `db:"stadium_id"`
		Name      string    `db:"name"`
		CityID    uint      `db:"city_id"`
		CreatedAt time.Time `db:"created_at"`
		UpdatedAt time.Time `db:"updated_at"`
	}
)

// NewStadium maps the domain stadium to its database row.
func NewStadium(s football.Stadium) Stadium {
	return Stadium{
		StadiumID: s.StadiumID,
		Name:      s.Name,
		CityID:    s.CityID,
	}
}

// TableName returns the name of the table the row is stored in.
func (s Stadium) TableName() string {
	return "stadium"
}

// ToDomain maps the database row back to its domain entity.
func (s Stadium) ToDomain() football.Stadium {
	return football.Stadium{
		StadiumID: s.StadiumID,
		Name:      s.Name,
		CityID:    s.CityID,
	}
}
