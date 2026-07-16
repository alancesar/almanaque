package football

import (
	"time"
)

type (
	SeasonStats struct {
		SeasonID            uint      `json:"season_id"`
		Name                string    `json:"name"`
		AvgAttendance       uint      `json:"avg_attendance"`
		AvgTotalAttempts    float64   `json:"avg_total_attempts"`
		GoalsPerMatch       float64   `json:"goals_per_match"`
		GoalsScored         uint      `json:"goals_scored"`
		MatchesPlayed       uint      `json:"matches_played"`
		QualifiedTeams      uint      `json:"qualified_teams"`
		RedCardsPerMatch    float64   `json:"red_cards_per_match"`
		YellowCardsPerMatch float64   `json:"yellow_cards_per_match"`
		StartDate           time.Time `json:"start_date"`
		EndDate             time.Time `json:"end_date"`
	}

	CompetitionStats struct {
		CompetitionID uint          `json:"competition_id"`
		SeasonStats   []SeasonStats `json:"season_stats"`
	}
)
