package football

type (
	// SeasonTeam is a team that played a season, with its line in the group
	// or league table when the season stored one.
	SeasonTeam struct {
		Team
		// GroupID is nil when the team has no stored table line or its stage
		// has no groups.
		GroupID      *uint `json:"group_id,omitempty"`
		Position     uint  `json:"position"`
		Played       uint  `json:"played"`
		Won          uint  `json:"won"`
		Drawn        uint  `json:"drawn"`
		Lost         uint  `json:"lost"`
		GoalsFor     uint  `json:"goals_for"`
		GoalsAgainst uint  `json:"goals_against"`
		Points       uint  `json:"points"`
		// Champion tells whether the team won the season.
		Champion bool `json:"champion"`
	}
)
