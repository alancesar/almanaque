package entity

import (
	"database/sql"

	"almanaque/pkg/football"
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
		StadiumPlace
		MatchCount      uint `db:"match_count"`
		TotalAttendance uint `db:"total_attendance"`
	}
)

// ToDomain maps the row to its domain entity.
func (s StadiumSummary) ToDomain() football.StadiumSummary {
	stadium := football.Stadium{
		StadiumID: s.StadiumID,
		Name:      s.Name,
		CityID:    uintVal(s.CityID),
	}

	s.StadiumMetadata.applyTo(&stadium)
	s.StadiumPlace.applyTo(&stadium)

	summary := football.StadiumSummary{
		Stadium:         stadium,
		Matches:         s.MatchCount,
		TotalAttendance: s.TotalAttendance,
	}

	if s.MatchCount > 0 {
		summary.AverageAttendance = (s.TotalAttendance + s.MatchCount/2) / s.MatchCount
	}

	return summary
}
