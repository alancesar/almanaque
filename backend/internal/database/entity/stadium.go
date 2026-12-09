package entity

import (
	"time"

	"fifa-dataset/pkg/football"
)

type (
	// Stadium is the database row of the stadium table, optionally enriched
	// with curated attributes from stadium_metadata on read queries.
	Stadium struct {
		StadiumID  uint      `db:"stadium_id"`
		Name       string    `db:"name"`
		CityID     uint      `db:"city_id"`
		Capacity   uint      `db:"capacity"`
		OpenedYear uint      `db:"opened_year"`
		Latitude   *float64  `db:"latitude"`
		Longitude  *float64  `db:"longitude"`
		PhotoURL   string    `db:"photo_url"`
		CreatedAt  time.Time `db:"created_at"`
		UpdatedAt  time.Time `db:"updated_at"`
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
	stadium := football.Stadium{
		StadiumID:  s.StadiumID,
		Name:       s.Name,
		CityID:     s.CityID,
		Capacity:   s.Capacity,
		OpenedYear: s.OpenedYear,
		PhotoURL:   s.PhotoURL,
	}

	if s.Latitude != nil && s.Longitude != nil {
		stadium.Location = &football.Location{
			Latitude:  *s.Latitude,
			Longitude: *s.Longitude,
		}
	}

	return stadium
}
