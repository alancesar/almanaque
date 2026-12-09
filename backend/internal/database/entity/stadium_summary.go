package entity

import (
	"fifa-dataset/pkg/football"
)

type (
	// StadiumSummary is the row ListStadiums reads: a stadium, its curated
	// metadata, its city and country, and its matches in a season. It is a
	// query result, not a table of its own.
	StadiumSummary struct {
		StadiumID       uint     `db:"stadium_id"`
		Name            string   `db:"name"`
		CityID          uint     `db:"city_id"`
		Capacity        uint     `db:"capacity"`
		OpenedYear      uint     `db:"opened_year"`
		Latitude        *float64 `db:"latitude"`
		Longitude       *float64 `db:"longitude"`
		PhotoURL        string   `db:"photo_url"`
		CityName        string   `db:"city_name"`
		CountryCode     string   `db:"country_code"`
		CountryName     string   `db:"country_name"`
		MatchCount      uint     `db:"match_count"`
		TotalAttendance uint     `db:"total_attendance"`
	}
)

// ToDomain maps the row to its domain entity.
func (s StadiumSummary) ToDomain() football.StadiumSummary {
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

	summary := football.StadiumSummary{
		Stadium:         stadium,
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
