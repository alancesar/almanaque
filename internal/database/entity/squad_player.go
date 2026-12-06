package entity

import "fifa-dataset/pkg/football"

type (
	SquadPlayer struct {
		TeamID    uint   `db:"team_id"`
		PlayerID  uint   `db:"player_id"`
		SeasonID  uint   `db:"season_id"`
		JerseyNum *uint  `db:"jersey_num"`
		Position  string `db:"position"`
	}
)

func NewSquadPlayer(s football.SquadPlayer) SquadPlayer {
	return SquadPlayer{
		PlayerID:  s.PlayerID,
		TeamID:    s.TeamID,
		SeasonID:  s.SeasonID,
		JerseyNum: s.JerseyNum,
		Position:  s.Position.String(),
	}
}

func (s SquadPlayer) TableName() string {
	return "squad_player"
}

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
