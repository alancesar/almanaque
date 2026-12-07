package entity

import "fifa-dataset/pkg/football"

type (
	// SquadPlayer is the database row of the squad player table.
	SquadPlayer struct {
		TeamID    uint   `db:"team_id"`
		PlayerID  uint   `db:"player_id"`
		SeasonID  uint   `db:"season_id"`
		JerseyNum *uint  `db:"jersey_num"`
		Position  string `db:"position"`
	}
)

// NewSquadPlayer maps the domain squad player to its database row.
func NewSquadPlayer(s football.SquadPlayer) SquadPlayer {
	return SquadPlayer{
		PlayerID:  s.PlayerID,
		TeamID:    s.TeamID,
		SeasonID:  s.SeasonID,
		JerseyNum: s.JerseyNum,
		Position:  s.Position.String(),
	}
}

// TableName returns the name of the table the row is stored in.
func (s SquadPlayer) TableName() string {
	return "squad_player"
}

// ToDomain maps the database row back to its domain entity.
func (s SquadPlayer) ToDomain() football.SquadPlayer {
	return football.SquadPlayer{
		Player: football.Player{
			PlayerID: s.PlayerID,
		},
		TeamID:    s.TeamID,
		SeasonID:  s.SeasonID,
		JerseyNum: s.JerseyNum,
		Position:  football.ParsePlayerPosition(s.Position),
	}
}
