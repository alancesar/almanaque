package entity

import (
	"time"

	"fifa-dataset/pkg/football"
)

type (
	// Player is the database row of the player table.
	Player struct {
		PlayerID  uint      `db:"player_id"`
		Name      string    `db:"name"`
		ShortName string    `db:"short_name"`
		BirthDate time.Time `db:"birth_date"`
		Weight    float32   `db:"weight"`
		Height    float32   `db:"height"`
		CreatedAt time.Time `db:"created_at"`
		UpdatedAt time.Time `db:"updated_at"`
	}
)

// NewPlayer maps the domain player to its database row.
func NewPlayer(p football.Player) Player {
	return Player{
		PlayerID:  p.PlayerID,
		Name:      p.Name,
		ShortName: p.ShortName,
		BirthDate: p.BirthDate,
		Weight:    p.Weight,
		Height:    p.Height,
	}
}

// TableName returns the name of the table the row is stored in.
func (p Player) TableName() string {
	return "player"
}

// ToDomain maps the database row back to its domain entity.
func (p Player) ToDomain() football.Player {
	return football.Player{
		PlayerID:  p.PlayerID,
		Name:      p.Name,
		ShortName: p.ShortName,
		BirthDate: p.BirthDate,
		Weight:    p.Weight,
		Height:    p.Height,
	}
}
