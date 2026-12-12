package entity

import (
	"database/sql"

	"fifa-dataset/pkg/football"
)

type (
	// StadiumSeason is the row GetStadiumDetails reads for each season a
	// stadium hosted matches in. It is a query result, not a table of its own.
	StadiumSeason struct {
		SeasonID        uint         `db:"season_id"`
		CompetitionID   uint         `db:"competition_id"`
		Name            string       `db:"name"`
		StartDate       sql.NullTime `db:"start_date"`
		MatchCount      uint         `db:"match_count"`
		TotalAttendance uint         `db:"total_attendance"`
	}
)

// ToDomain maps the row to its domain entity.
func (s StadiumSeason) ToDomain() football.StadiumSeason {
	return football.StadiumSeason{
		SeasonID:        s.SeasonID,
		CompetitionID:   s.CompetitionID,
		Name:            s.Name,
		StartDate:       s.StartDate.Time,
		Matches:         s.MatchCount,
		TotalAttendance: s.TotalAttendance,
	}
}
