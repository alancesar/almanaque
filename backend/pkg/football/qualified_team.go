package football

type (
	// QualifiedTeam is a team FIFA lists as qualified for a season, whether or
	// not a match names it yet.
	QualifiedTeam struct {
		SeasonID      uint `json:"season_id"`
		CompetitionID uint `json:"competition_id"`
		TeamID        uint `json:"team_id"`
		// CountryCode is the team's country, as FIFA sends it.
		CountryCode string `json:"country_code"`
	}
)
