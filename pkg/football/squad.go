package football

const (
	Goalkeeper Position = 0
	Defender   Position = 1
	Midfielder Position = 2
	Forward    Position = 3
)

type (
	Position uint

	SquadPlayer struct {
		Player
		TeamID    uint     `json:"team_id"`
		SeasonID  uint     `json:"season_id"`
		JerseyNum *uint    `json:"jersey_num"`
		Position  Position `json:"position"`
	}

	Squad struct {
		CompetitionID uint          `json:"competition_id"`
		SeasonID      uint          `json:"season_id"`
		TeamID        uint          `json:"squad_id"`
		Players       []SquadPlayer `json:"players"`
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
