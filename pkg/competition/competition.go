package competition

import (
	"time"
)

const (
	Goalkeeper Position = 0
	Defender   Position = 1
	Midfielder Position = 2
	Forward    Position = 3

	Male   Gender = 1
	Female Gender = 2

	Club     TeamType = 0
	National TeamType = 1

	Knockout   StageType = 0
	GroupStage StageType = 1
)

type (
	Position  uint
	Gender    uint
	TeamType  uint
	StageType uint

	Competition struct {
		CompetitionID uint   `json:"competition_id"`
		Name          string `json:"name"`
		Gender        Gender
	}

	Season struct {
		SeasonID      uint     `json:"season_id"`
		CompetitionID uint     `json:"competition_id"`
		Name          string   `json:"name"`
		Abbreviation  string   `json:"abbreviation"`
		HostTeams     []uint   `json:"host_teams"`
		Members       []string `json:"members"`
	}

	Squad struct {
		CompetitionID uint          `json:"competition_id"`
		SeasonID      uint          `json:"season_id"`
		TeamID        uint          `json:"squad_id"`
		Players       []PlayerSquad `json:"players"`
	}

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

	Team struct {
		TeamID          uint     `json:"team_id"`
		CountryCode     string   `json:"country_code"`
		AssociationID   string   `json:"association_id"`
		ConfederationID string   `json:"confederation_id"`
		Name            string   `json:"name"`
		DisplayName     string   `json:"display_name"`
		ShortName       string   `json:"short_name"`
		Gender          Gender   `json:"gender"`
		Type            TeamType `json:"type"`
	}

	Stage struct {
		StageID       uint      `json:"stage_id"`
		SeasonID      uint      `json:"season_id"`
		Name          string    `json:"name"`
		CompetitionID uint      `json:"competition_id"`
		StartDate     time.Time `json:"start_date"`
		EndDate       time.Time `json:"end_date"`
		Type          StageType `json:"type"`
		Order         uint      `json:"order"`
	}

	Group struct {
		GroupID       uint      `json:"group_id"`
		SeasonID      uint      `json:"season_id"`
		CompetitionID uint      `json:"competition_id"`
		StageID       uint      `json:"stage_id"`
		Name          string    `json:"name"`
		StartDate     time.Time `json:"start_date"`
		EndDate       time.Time `json:"end_date"`
		Order         uint      `json:"order"`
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

func (g Gender) String() string {
	switch g {
	case Male:
		return "Male"
	case Female:
		return "Female"
	default:
		return "Unknown"
	}
}

func (t TeamType) String() string {
	switch t {
	case Club:
		return "Club"
	case National:
		return "National"
	default:
		return "Unknown"
	}
}

func (s StageType) String() string {
	switch s {
	case Knockout:
		return "Knockout"
	case GroupStage:
		return "GroupStage"
	default:
		return "Unknown"
	}
}
