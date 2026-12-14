package football

type (
	// SubstitutionReview is a substitution FIFA sent without one of its
	// players, waiting for the admin to name it. PlayerOff or PlayerOn is nil
	// for the missing side; Candidates are the players of the team's match
	// squad that can fill it.
	SubstitutionReview struct {
		MatchID      uint   `json:"match_id"`
		SeasonID     uint   `json:"season_id"`
		SeasonName   string `json:"season_name"`
		HomeTeamName string `json:"home_team_name"`
		AwayTeamName string `json:"away_team_name"`
		TeamID       uint   `json:"team_id"`
		TeamName     string `json:"team_name"`
		// Sequence is the substitution's position in FIFA's list for the team;
		// with MatchID and TeamID it identifies the review.
		Sequence   uint           `json:"sequence"`
		Minute     string         `json:"minute"`
		Period     string         `json:"period"`
		PlayerOff  *ReviewPlayer  `json:"player_off"`
		PlayerOn   *ReviewPlayer  `json:"player_on"`
		Candidates []ReviewPlayer `json:"candidates"`
	}

	// ReviewPlayer is a player shown in a substitution review: the known side
	// of the substitution or one of the candidates for the missing one.
	ReviewPlayer struct {
		PlayerID    uint   `json:"player_id"`
		Name        string `json:"name"`
		ShirtNumber uint   `json:"shirt_number"`
		Position    string `json:"position"`
	}
)

// MissingOn reports whether the player who came on is the missing side.
func (r SubstitutionReview) MissingOn() bool {
	return r.PlayerOn == nil
}
