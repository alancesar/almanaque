package football

type (
	// ThirdPlaceEntry is one team in the ranking of the third-placed teams of
	// the groups, which decides the best ones that go through to the knockout
	// stage. Standing.Position is the rank in this ranking, not in the group.
	ThirdPlaceEntry struct {
		StandingEntry
		// Group is the group the team finished third in.
		Group Group `json:"group"`
	}
)
