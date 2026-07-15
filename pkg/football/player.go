package football

import (
	"time"
)

type (
	Player struct {
		PlayerID  uint      `json:"player_id"`
		Name      string    `json:"name"`
		ShortName string    `json:"short_name"`
		BirthDate time.Time `json:"birth_date"`
		Weight    float32   `json:"width"`
		Height    float32   `json:"height"`
	}
)
