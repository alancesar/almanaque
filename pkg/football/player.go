package football

import (
	"time"
)

const (
	Goalkeeper Position = 0
	Defender   Position = 1
	Midfielder Position = 2
	Forward    Position = 3
)

type (
	Position uint

	Player struct {
		PlayerID  uint      `json:"player_id"`
		Name      string    `json:"name"`
		ShortName string    `json:"short_name"`
		BirthDate time.Time `json:"birth_date"`
		Weight    float32   `json:"width"`
		Height    float32   `json:"height"`
	}

	PlayerSquad struct {
		Player
		JerseyNum uint     `json:"jersey_num"`
		Position  Position `json:"position"`
	}

	Squad struct {
		CompetitionID uint          `json:"competition_id"`
		SeasonID      uint          `json:"season_id"`
		TeamID        uint          `json:"squad_id"`
		Players       []PlayerSquad `json:"players"`
	}
)

func (p Position) String() string {
	switch p {
	case Goalkeeper:
		return "Goalkeeper"
	case Defender:
		return "Defender"
	case Midfielder:
		return "Midfielder"
	case Forward:
		return "Forward"
	default:
		return "Unknown"
	}
}
