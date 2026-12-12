package entity

type (
	// SeasonAwardYear is a SeasonAward joined with its season's competition and the year it started.
	SeasonAwardYear struct {
		SeasonAward
		CompetitionID uint `db:"competition_id"`
		Year          uint `db:"year"`
	}
)
