package entity

import (
	"time"

	"fifa-dataset/pkg/football"
)

type (
	// SeasonStats is the database row of the season stats table.
	SeasonStats struct {
		SeasonID            uint      `db:"season_id"`
		AvgAttendance       uint      `db:"avg_attendance"`
		AvgTotalAttempts    float64   `db:"avg_total_attempts"`
		GoalsPerMatch       float64   `db:"goals_per_match"`
		GoalsScored         uint      `db:"goals_scored"`
		MatchesPlayed       uint      `db:"matches_played"`
		QualifiedTeams      uint      `db:"qualified_teams"`
		RedCardsPerMatch    float64   `db:"red_cards_per_match"`
		YellowCardsPerMatch float64   `db:"yellow_cards_per_match"`
		StartDate           time.Time `db:"start_date"`
		EndDate             time.Time `db:"end_date"`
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
		StartDate:           s.StartDate,
		EndDate:             s.EndDate,
	}
}

// TableName returns the name of the table the row is stored in.
func (s SeasonStats) TableName() string {
	return "season_stats"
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
		StartDate:           s.StartDate,
		EndDate:             s.EndDate,
	}
}
