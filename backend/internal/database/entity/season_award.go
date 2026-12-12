package entity

import "fifa-dataset/pkg/football"

type (
	// SeasonAward is the database row of the season award table.
	SeasonAward struct {
		SeasonID uint   `db:"season_id"`
		Kind     string `db:"kind"`
		PlayerID uint   `db:"player_id"`
		TeamID   uint   `db:"team_id"`
		Position uint   `db:"position"`
	}
)

// NewSeasonAward maps the domain award to its database row.
func NewSeasonAward(a football.SeasonAward) SeasonAward {
	return SeasonAward{
		SeasonID: a.SeasonID,
		Kind:     a.Kind.String(),
		PlayerID: a.PlayerID,
		TeamID:   a.TeamID,
		Position: a.Position,
	}
}

// ToDomain maps the database row back to its domain entity.
func (a SeasonAward) ToDomain() football.SeasonAward {
	return football.SeasonAward{
		SeasonID: a.SeasonID,
		Kind:     football.ParseAwardKind(a.Kind),
		PlayerID: a.PlayerID,
		TeamID:   a.TeamID,
		Position: a.Position,
	}
}
