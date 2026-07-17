package football

const (
	// Position values. Numbering follows FIFA's swagger spec
	// (docs/swagger_v1.json, TeamPlayer.Position), which continues past
	// Forward with 4=Unknown, 5=W, 6=P, 7=VAR and 8=Substitute. Those are not
	// modeled here, so String reports them as "Unknown"; only 0-3 appear in
	// the sampled World Cup squads.
	Goalkeeper Position = 0
	Defender   Position = 1
	Midfielder Position = 2
	Forward    Position = 3
)

type (
	// Position is where a player lines up. FIFA's 0 is Goalkeeper — a real,
	// meaningful zero, so an absent Position reads as a goalkeeper.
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
	default:
		return "Unknown"
	}
}
