package entity

import (
	"fifa-dataset/pkg/football"
)

type (
	// StadiumSummary is the row ListStadiums reads: a stadium, its city and
	// country, and its matches in a season. It is a query result, not a
	// table of its own.
	StadiumSummary struct {
		StadiumID       uint   `db:"stadium_id"`
		Name            string `db:"name"`
		CityID          uint   `db:"city_id"`
		CityName        string `db:"city_name"`
		CountryCode     string `db:"country_code"`
		CountryName     string `db:"country_name"`
		MatchCount      uint   `db:"match_count"`
		TotalAttendance uint   `db:"total_attendance"`
	}
)

// ToDomain maps the row to its domain entity.
func (s StadiumSummary) ToDomain() football.StadiumSummary {
	summary := football.StadiumSummary{
		Stadium: football.Stadium{
			StadiumID: s.StadiumID,
			Name:      s.Name,
			CityID:    s.CityID,
		},
		CityName:        s.CityName,
		CountryCode:     s.CountryCode,
		CountryName:     s.CountryName,
		Matches:         s.MatchCount,
		TotalAttendance: s.TotalAttendance,
	}

	if s.MatchCount > 0 {
		summary.AverageAttendance = (s.TotalAttendance + s.MatchCount/2) / s.MatchCount
	}

	return summary
}
