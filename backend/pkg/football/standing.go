package football

type (
	// Standing is one team's line in a group or league table, as FIFA
	// computes it: the table is stored, not derived from the matches.
	Standing struct {
		SeasonID      uint `json:"season_id"`
		CompetitionID uint `json:"competition_id"`
		StageID       uint `json:"stage_id"`
		// GroupID is nil for a stage without groups.
		GroupID *uint `json:"group_id,omitempty"`
		TeamID  uint  `json:"team_id"`
		// Position is the team's rank within its group, 1 being first.
		Position       uint `json:"position"`
		Played         uint `json:"played"`
		Won            uint `json:"won"`
		Drawn          uint `json:"drawn"`
		Lost           uint `json:"lost"`
		GoalsFor       uint `json:"goals_for"`
		GoalsAgainst   uint `json:"goals_against"`
		GoalDifference int  `json:"goal_difference"`
		Points         uint `json:"points"`
		// QualificationStatus is FIFA's word for what the team's position
		// means, such as "ConfirmedQualified"; empty when FIFA sent none.
		QualificationStatus string `json:"qualification_status"`
		// FairPlayCoefficient and TeamConductScore are FIFA's tie-break
		// inputs, kept as sent.
		FairPlayCoefficient float64 `json:"fair_play_coefficient"`
		TeamConductScore    int     `json:"team_conduct_score"`
	}

	// StandingEntry is a Standing with the team it belongs to, for display.
	StandingEntry struct {
		Standing
		Team Team `json:"team"`
	}

	// GroupStanding is one group's table: its entries ordered by position. A
	// stage without groups comes back as a single GroupStanding with a zero
	// Group.
	GroupStanding struct {
		Group   Group           `json:"group"`
		Entries []StandingEntry `json:"entries"`
	}
)
