package entity

import (
	"database/sql"

	"fifa-dataset/pkg/football"
)

type (
	// SquadPlayer is the database row of the squad player table.
	SquadPlayer struct {
		TeamID    uint          `db:"team_id"`
		PlayerID  uint          `db:"player_id"`
		SeasonID  uint          `db:"season_id"`
		JerseyNum sql.NullInt64 `db:"jersey_num"`
		Position  string        `db:"position"`
	}
)

// NewSquadPlayer maps the domain squad player to its database row.
func NewSquadPlayer(s football.SquadPlayer) SquadPlayer {
	return SquadPlayer{
		PlayerID:  s.PlayerID,
		TeamID:    s.TeamID,
		SeasonID:  s.SeasonID,
		JerseyNum: nullUintPtr(s.JerseyNum),
		Position:  s.Position.String(),
	}
}

// ToDomain maps the database row back to its domain entity.
func (s SquadPlayer) ToDomain() football.SquadPlayer {
	return football.SquadPlayer{
		Player: football.Player{
			PlayerID: s.PlayerID,
		},
		TeamID:    s.TeamID,
		SeasonID:  s.SeasonID,
		JerseyNum: uintPtr(s.JerseyNum),
		Position:  football.ParsePlayerPosition(s.Position),
	}
}
