package football

type (
	// MatchFilter narrows the matches of a season. Optional filters are
	// pointers because 0 is a real ID, and they combine with AND.
	MatchFilter struct {
		SeasonID uint `json:"season_id"`
		// StageID keeps only the matches of one stage.
		StageID *uint `json:"stage_id,omitempty"`
		// GroupID keeps only the matches of one group.
		GroupID *uint `json:"group_id,omitempty"`
		// TeamID keeps the matches the team plays, home or away.
		TeamID *uint `json:"team_id,omitempty"`
		// Status keeps only the matches in that status (e.g. ToBePlayed for
		// the upcoming fixtures). Nil keeps them all.
		Status *MatchStatus `json:"status,omitempty"`
	}
)
