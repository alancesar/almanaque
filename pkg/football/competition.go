package football

const (
	Male   Gender = 1
	Female Gender = 2
)

type (
	Gender uint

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
)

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
