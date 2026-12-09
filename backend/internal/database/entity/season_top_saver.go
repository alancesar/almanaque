package entity

import "fifa-dataset/pkg/football"

type (
	// SeasonTopSaver is the database row of the season top saver table.
	SeasonTopSaver struct {
		SeasonPlayerRanking
		Saves     uint    `db:"saves"`
		SavesRate float64 `db:"saves_rate"`
	}
)

// NewSeasonTopSaver maps the domain top saver to its database row.
func NewSeasonTopSaver(s football.TopSaver) SeasonTopSaver {
	return SeasonTopSaver{
		SeasonPlayerRanking: NewSeasonPlayerRanking(s.PlayerRanking),
		Saves:               s.Saves,
		SavesRate:           s.SavesRate,
	}
}

// ToDomain maps the database row back to its domain entity.
func (s SeasonTopSaver) ToDomain() football.TopSaver {
	return football.TopSaver{
		PlayerRanking: s.SeasonPlayerRanking.ToDomain(),
		Saves:         s.Saves,
		SavesRate:     s.SavesRate,
	}
}
