package entity

import (
	"database/sql"
	"time"

	"fifa-dataset/pkg/football"
)

type (
	// Player is the database row of the player table.
	Player struct {
		PlayerID  uint         `db:"player_id"`
		Name      string       `db:"name"`
		ShortName string       `db:"short_name"`
		BirthDate sql.NullTime `db:"birth_date"`
		Weight    float64      `db:"weight"`
		Height    float64      `db:"height"`
		CreatedAt time.Time    `db:"created_at"`
		UpdatedAt time.Time    `db:"updated_at"`
	}
)

// NewPlayer maps the domain player to its database row.
func NewPlayer(p football.Player) Player {
	return Player{
		PlayerID:  p.PlayerID,
		Name:      p.Name,
		ShortName: p.ShortName,
		BirthDate: nullTime(p.BirthDate),
		Weight:    float64(p.Weight),
		Height:    float64(p.Height),
	}
}

// ToDomain maps the database row back to its domain entity.
func (p Player) ToDomain() football.Player {
	return football.Player{
		PlayerID:  p.PlayerID,
		Name:      p.Name,
		ShortName: p.ShortName,
		BirthDate: p.BirthDate.Time,
		Weight:    float32(p.Weight),
		Height:    float32(p.Height),
	}
}
