package entity

type (
	// PlayerSeasonScoring is a player's goals and assists in a season as the
	// scoring table stores them.
	PlayerSeasonScoring struct {
		SeasonID uint `db:"season_id"`
		Goals    uint `db:"goals"`
		Assists  uint `db:"assists"`
	}
)
