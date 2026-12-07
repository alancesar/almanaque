package football

type (
	// MatchEntry is a match as a listing shows it: the match next to the teams,
	// stage and group it names. Match.Stadium is filled in full.
	MatchEntry struct {
		Match
		Home  Team  `json:"home"`
		Away  Team  `json:"away"`
		Stage Stage `json:"stage"`
		// Group is nil for a match outside a group, such as a knockout match.
		Group *Group `json:"group,omitempty"`
	}
)
