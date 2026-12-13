package entity

import (
	"database/sql"

	"fifa-dataset/pkg/football"
)

const (
	// SourceFIFA marks a row stored from what FIFA's API sent.
	SourceFIFA = "fifa"
	// SourceDerived marks a row recomputed from the stored matches.
	SourceDerived = "derived"
)

type (
	// SeasonStats is the database row of the season stats table.
	SeasonStats struct {
		SeasonID            uint         `db:"season_id"`
		AvgAttendance       uint         `db:"avg_attendance"`
		AvgTotalAttempts    float64      `db:"avg_total_attempts"`
		GoalsPerMatch       float64      `db:"goals_per_match"`
		GoalsScored         uint         `db:"goals_scored"`
		MatchesPlayed       uint         `db:"matches_played"`
		QualifiedTeams      uint         `db:"qualified_teams"`
		RedCardsPerMatch    float64      `db:"red_cards_per_match"`
		YellowCardsPerMatch float64      `db:"yellow_cards_per_match"`
		StartDate           sql.NullTime `db:"start_date"`
		EndDate             sql.NullTime `db:"end_date"`
		Source              string       `db:"source"`
	}
)

// NewSeasonStats maps the domain season stats to its database row.
func NewSeasonStats(s football.SeasonStats) SeasonStats {
	return SeasonStats{
		SeasonID:            s.SeasonID,
		AvgAttendance:       s.AvgAttendance,
		AvgTotalAttempts:    s.AvgTotalAttempts,
		GoalsPerMatch:       s.GoalsPerMatch,
		GoalsScored:         s.GoalsScored,
		MatchesPlayed:       s.MatchesPlayed,
		QualifiedTeams:      s.QualifiedTeams,
		RedCardsPerMatch:    s.RedCardsPerMatch,
		YellowCardsPerMatch: s.YellowCardsPerMatch,
		StartDate:           nullTime(s.StartDate),
		EndDate:             nullTime(s.EndDate),
		Source:              SourceFIFA,
	}
}

// ToDomain maps the database row back to its domain entity. The season's name
// is not stored here, so it comes back empty.
func (s SeasonStats) ToDomain() football.SeasonStats {
	return football.SeasonStats{
		SeasonID:            s.SeasonID,
		AvgAttendance:       s.AvgAttendance,
		AvgTotalAttempts:    s.AvgTotalAttempts,
		GoalsPerMatch:       s.GoalsPerMatch,
		GoalsScored:         s.GoalsScored,
		MatchesPlayed:       s.MatchesPlayed,
		QualifiedTeams:      s.QualifiedTeams,
		RedCardsPerMatch:    s.RedCardsPerMatch,
		YellowCardsPerMatch: s.YellowCardsPerMatch,
		StartDate:           s.StartDate.Time,
		EndDate:             s.EndDate.Time,
	}
}
