package entity

type (
	// ReviewCandidate is a player of a team's match squad that can fill a
	// review's missing side.
	ReviewCandidate struct {
		PlayerID    uint   `db:"player_id"`
		Name        string `db:"name"`
		ShirtNumber uint   `db:"shirt_number"`
		Position    string `db:"position"`
	}
)
