package football

type (
	// HeadToHeadFilter selects the two teams to compare and optionally narrows
	// the history to one competition or caps how many recent matches are returned.
	HeadToHeadFilter struct {
		TeamAID uint `json:"team_a_id"`
		TeamBID uint `json:"team_b_id"`
		// CompetitionID narrows the history to one competition. Nil includes
		// every stored competition.
		CompetitionID *uint `json:"competition_id,omitempty"`
		// RecentLimit caps how many recent matches are returned. Nil uses the
		// usecase default (10).
		RecentLimit *uint `json:"recent_limit,omitempty"`
	}

	// HeadToHead is the historical record between two teams across stored
	// played matches. Matches decided by a penalty shootout count as draws in
	// the overall record, with shootout wins tracked separately per side.
	HeadToHead struct {
		TeamA         HeadToHeadSide          `json:"team_a"`
		TeamB         HeadToHeadSide          `json:"team_b"`
		MatchesPlayed uint                    `json:"matches_played"`
		Draws         uint                    `json:"draws"`
		TotalGoals    uint                    `json:"total_goals"`
		GoalsPerMatch float64                 `json:"goals_per_match"`
		BiggestWin    *HeadToHeadMatch        `json:"biggest_win,omitempty"`
		FirstMatch    *HeadToHeadMatch        `json:"first_match,omitempty"`
		LastMatch     *HeadToHeadMatch        `json:"last_match,omitempty"`
		RecentMatches []HeadToHeadMatch       `json:"recent_matches"`
		Competitions  []HeadToHeadCompetition `json:"competitions"`
		TopScorers    []HeadToHeadTopScorer   `json:"top_scorers"`
	}

	// HeadToHeadSide holds one team's record in a head-to-head matchup.
	HeadToHeadSide struct {
		Team                Team `json:"team"`
		Wins                uint `json:"wins"`
		PenaltyShootoutWins uint `json:"penalty_shootout_wins"`
		GoalsFor            uint `json:"goals_for"`
		GoalsAgainst        uint `json:"goals_against"`
		CleanSheets         uint `json:"clean_sheets"`
		// Form holds up to the last 5 match outcomes from this team's
		// perspective ("W", "D" or "L"), most recent first. Penalty shootouts
		// count as "D".
		Form       []string         `json:"form"`
		BiggestWin *HeadToHeadMatch `json:"biggest_win,omitempty"`
	}

	// HeadToHeadMatch is a played match in a head-to-head history, enriched
	// with competition, season, stage and team names so listings need no extra
	// lookups.
	HeadToHeadMatch struct {
		Match
		CompetitionName string `json:"competition_name"`
		SeasonName      string `json:"season_name"`
		StageName       string `json:"stage_name"`
		HomeTeamName    string `json:"home_team_name"`
		AwayTeamName    string `json:"away_team_name"`
		// HomeCountryCode and AwayCountryCode are those of the team that played,
		// which can be one that a side of the matchup inherited.
		HomeCountryCode string `json:"home_country_code"`
		AwayCountryCode string `json:"away_country_code"`
	}

	// HeadToHeadCompetition breaks down a head-to-head record for one
	// competition.
	HeadToHeadCompetition struct {
		CompetitionID uint   `json:"competition_id"`
		Name          string `json:"name"`
		MatchesPlayed uint   `json:"matches_played"`
		TeamAWins     uint   `json:"team_a_wins"`
		TeamBWins     uint   `json:"team_b_wins"`
		Draws         uint   `json:"draws"`
		TeamAGoals    uint   `json:"team_a_goals"`
		TeamBGoals    uint   `json:"team_b_goals"`
	}

	// HeadToHeadTopScorer is a player's goal tally in the matchup, excluding
	// own goals and penalty shootout kicks.
	HeadToHeadTopScorer struct {
		Player Player `json:"player"`
		// TeamID is the side of the matchup the goals count for.
		TeamID uint `json:"team_id"`
		Goals  uint `json:"goals"`
	}
)
