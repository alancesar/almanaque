package fifa

type (
	// SeasonBracketResponse is FIFA's season bracket payload. Only the winner
	// is read: the bracket's matches are already stored from the calendar.
	SeasonBracketResponse struct {
		Winner *struct {
			IDTeam string `json:"IdTeam"`
		} `json:"Winner"`
	}
)

// ChampionID returns the winning team's ID, or nil while the season has no winner.
func (br SeasonBracketResponse) ChampionID() *uint {
	if br.Winner == nil || br.Winner.IDTeam == "" {
		return nil
	}

	return new(stringToUint(br.Winner.IDTeam))
}
