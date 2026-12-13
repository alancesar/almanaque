package football

import (
	"time"
)

type (
	// SeasonStats is one season's aggregate numbers, as FIFA computes them —
	// nothing here is derived locally.
	//
	// Zero is not the same as "none": FIFA never recorded attendance or cards
	// for the early tournaments, so the 1930 World Cup reports AvgAttendance 0
	// and YellowCardsPerMatch 0 rather than omitting them. Treat a 0 on an
	// old season as missing data.
	SeasonStats struct {
		SeasonID uint `json:"season_id"`
		// Name is the season's name, e.g. "1930 FIFA World Cup Uruguay™".
		Name string `json:"name"`
		// AvgAttendance is the mean attendance per match.
		AvgAttendance uint `json:"avg_attendance"`
		// AvgTotalAttempts is the mean shots per match, both sides combined.
		AvgTotalAttempts float64 `json:"avg_total_attempts"`
		GoalsPerMatch    float64 `json:"goals_per_match"`
		GoalsScored      uint    `json:"goals_scored"`
		MatchesPlayed    uint    `json:"matches_played"`
		// QualifiedTeams is how many teams contested the season.
		QualifiedTeams      uint      `json:"qualified_teams"`
		RedCardsPerMatch    float64   `json:"red_cards_per_match"`
		YellowCardsPerMatch float64   `json:"yellow_cards_per_match"`
		StartDate           time.Time `json:"start_date"`
		EndDate             time.Time `json:"end_date"`
	}

	// SeasonRecompute reports what recomputing a season's statistics from its
	// stored matches wrote.
	SeasonRecompute struct {
		SeasonID uint `json:"season_id"`
		// StatsWritten is whether the season's aggregate row was written.
		StatsWritten bool `json:"stats_written"`
		// ScorersWritten is how many top scorer rows were inserted or updated.
		ScorersWritten uint `json:"scorers_written"`
		// ChampionWritten is whether a champion FIFA left empty was derived
		// from the table of the season's final league stage.
		ChampionWritten bool `json:"champion_written"`
	}

	// CompetitionStats gathers a competition's per-season statistics — for the
	// World Cup, every edition back to 1930.
	CompetitionStats struct {
		CompetitionID uint          `json:"competition_id"`
		SeasonStats   []SeasonStats `json:"season_stats"`
	}
)
