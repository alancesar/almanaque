package football

const (
	Club     TeamType = 0
	National TeamType = 1
)

type (
	TeamType uint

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
)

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
