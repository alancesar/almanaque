package entity

type (
	// SeasonTeamStatRanking is one line of a season team ranking read from
	// season_team_stat: the raw value of the ranked metric with the matches
	// the team has played. It is a read model, not a table.
	SeasonTeamStatRanking struct {
		TeamID        uint    `db:"team_id"`
		Value         float64 `db:"value"`
		MatchesPlayed uint    `db:"matches_played"`
	}
)
