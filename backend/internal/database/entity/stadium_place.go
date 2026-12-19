package entity

import (
	"database/sql"

	"almanaque/pkg/football"
)

type (
	// StadiumPlace holds the city and country columns LEFT JOINed onto
	// stadium read queries. A stadium without a city, or a city without a
	// country, leaves them NULL.
	StadiumPlace struct {
		CityName    sql.NullString `db:"city_name"`
		CountryCode sql.NullString `db:"country_code"`
		CountryName sql.NullString `db:"country_name"`
	}
)

func (p StadiumPlace) applyTo(stadium *football.Stadium) {
	stadium.CityName = p.CityName.String
	stadium.CountryCode = p.CountryCode.String
	stadium.CountryName = p.CountryName.String
}
