package football

const (
	// Position values. Numbering follows FIFA's swagger spec
	// (docs/swagger_v1.json, TeamPlayer.Position), which abbreviates them to
	// "GK", "D", "M", "F", "W" and "P"; the names here are FIFA's own
	// expansions, taken from the PositionLocalized field it sends alongside.
	Goalkeeper      Position = 0
	Defender        Position = 1
	Midfielder      Position = 2
	Forward         Position = 3
	UnknownPosition Position = 4
	Wing            Position = 5
	Pivot           Position = 6
	VAR             Position = 7
	Substitute      Position = 8
)

type (
	// Position is where a player lines up. FIFA's 0 is Goalkeeper — a real,
	// meaningful zero, so an absent Position reads as a goalkeeper.
	//
	// One list covers all three codes FIFA runs. Football squads use
	// Goalkeeper through Forward; futsal and beach soccer add Wing and Pivot
	// for the ala and pivô roles, though they use the football values too.
	// Verified against the Futsal World Cup 2024 (season 288439) and the Beach
	// Soccer World Cup 2025 (season 288910), whose squads span 0-6; no sampled
	// squad has reached VAR or Substitute.
	Position uint

	// SquadPlayer is a Player as registered for one team in one season: the
	// same person can appear in several squads, each with its own number and
	// position.
	SquadPlayer struct {
		Player
		TeamID   uint `json:"team_id"`
		SeasonID uint `json:"season_id"`
		// JerseyNum is the player's shirt number, nil when FIFA has not
		// assigned one yet.
		JerseyNum *uint    `json:"jersey_num"`
		Position  Position `json:"position"`
	}

	// Squad is one team's registered players for a competition and season.
	Squad struct {
		CompetitionID uint `json:"competition_id"`
		SeasonID      uint `json:"season_id"`
		TeamID        uint `json:"squad_id"`
		// Players excludes anyone replaced during the season — see
		// fifa.Client.GetSquads.
		Players []SquadPlayer `json:"players"`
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
	case Wing:
		return "Wing"
	case Pivot:
		return "Pivot"
	case VAR:
		return "VAR"
	case Substitute:
		return "Substitute"
	default:
		return "Unknown"
	}
}
