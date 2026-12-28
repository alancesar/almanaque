package football

type (
	// TeamHeirs maps the ID of a national team that no longer exists to the one
	// that inherits its matches: West Germany's to Germany's.
	TeamHeirs map[uint]uint
)

// Represents reports whether the matches of playedID count for teamID: it is
// the same team or one that teamID inherited. It is not mutual, so West Germany
// keeps only its own matches.
func (h TeamHeirs) Represents(playedID, teamID uint) bool {
	if playedID == teamID {
		return true
	}

	heirID, ok := h[playedID]

	return ok && heirID == teamID
}
