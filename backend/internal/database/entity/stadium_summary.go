package entity

import (
	"database/sql"

	"fifa-dataset/pkg/football"
)

type (
	// StadiumSummary is the row ListStadiums reads: a stadium, its curated
	// metadata, its city and country, and its matches in a season. It is a
	// query result, not a table of its own.
	StadiumSummary struct {
		StadiumID uint          `db:"stadium_id"`
		Name      string        `db:"name"`
		CityID    sql.NullInt64 `db:"city_id"`
		StadiumMetadata
		CityName        sql.NullString `db:"city_name"`
		CountryCode     sql.NullString `db:"country_code"`
		CountryName     sql.NullString `db:"country_name"`
		MatchCount      uint           `db:"match_count"`
		TotalAttendance uint           `db:"total_attendance"`
	}
)

// ToDomain maps the row to its domain entity.
func (s StadiumSummary) ToDomain() football.StadiumSummary {
	stadium := football.Stadium{
		StadiumID: s.StadiumID,
		Name:      s.Name,
		CityID:    uintVal(s.CityID),
	}

	s.applyTo(&stadium)

	summary := football.StadiumSummary{
		Stadium:         stadium,
		CityName:        s.CityName.String,
		CountryCode:     s.CountryCode.String,
		CountryName:     s.CountryName.String,
		Matches:         s.MatchCount,
		TotalAttendance: s.TotalAttendance,
	}

	if s.MatchCount > 0 {
		summary.AverageAttendance = (s.TotalAttendance + s.MatchCount/2) / s.MatchCount
	}

	return summary
}
