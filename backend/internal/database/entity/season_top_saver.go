package entity

import "fifa-dataset/pkg/football"

type (
	// SeasonTopSaver is the database row of the season top saver table.
	SeasonTopSaver struct {
		SeasonID      uint    `db:"season_id"`
		PlayerID      uint    `db:"player_id"`
		TeamID        uint    `db:"team_id"`
		Rank          uint    `db:"rank"`
		MatchesPlayed uint    `db:"matches_played"`
		MinutesPlayed uint    `db:"minutes_played"`
		Saves         uint    `db:"saves"`
		SavesRate     float64 `db:"saves_rate"`
	}
)

// NewSeasonTopSaver maps the domain top saver to its database row.
func NewSeasonTopSaver(s football.TopSaver) SeasonTopSaver {
	return SeasonTopSaver{
		SeasonID:      s.SeasonID,
		PlayerID:      s.PlayerID,
		TeamID:        s.TeamID,
		Rank:          s.Rank,
		MatchesPlayed: s.MatchesPlayed,
		MinutesPlayed: s.MinutesPlayed,
		Saves:         s.Saves,
		SavesRate:     s.SavesRate,
	}
}

// ToDomain maps the database row back to its domain entity.
func (s SeasonTopSaver) ToDomain() football.TopSaver {
	return football.TopSaver{
		SeasonID:      s.SeasonID,
		PlayerID:      s.PlayerID,
		TeamID:        s.TeamID,
		Rank:          s.Rank,
		MatchesPlayed: s.MatchesPlayed,
		MinutesPlayed: s.MinutesPlayed,
		Saves:         s.Saves,
		SavesRate:     s.SavesRate,
	}
}
