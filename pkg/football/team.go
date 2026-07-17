package football

const (
	// TeamType values. Numbering follows FIFA's swagger spec
	// (docs/swagger_v1.json, Team.Type), which also defines 2=Unknown and
	// 3=Other. Neither is modeled here, so String reports both as "Unknown".
	Club     TeamType = 0
	National TeamType = 1
)

type (
	// TeamType tells a club side from a national one. FIFA's 0 is Club — a
	// real, meaningful zero, so an absent Type reads as a club.
	TeamType uint

	// Team is a club or national side. Matches reference teams by ID only; the
	// rest of these fields come from GetTeam.
	Team struct {
		TeamID uint `json:"team_id"`
		// CountryCode is the country the team belongs to, e.g. "BRA".
		CountryCode string `json:"country_code"`
		// AssociationCode is the member association the team is registered
		// with, e.g. "BRA".
		AssociationCode string `json:"association_code"`
		// ConfederationCode is the confederation above that association,
		// e.g. "CONMEBOL".
		ConfederationCode string `json:"confederation_code"`
		// Name is the team's full name, e.g. "Palmeiras".
		Name string `json:"name"`
		// DisplayName is FIFA's short display name, e.g. "PAL".
		DisplayName string `json:"display_name"`
		// ShortName is the shortened club name FIFA uses in listings,
		// e.g. "Arminia Bielefeld" as "Bielefeld".
		ShortName string   `json:"short_name"`
		Gender    Gender   `json:"gender"`
		Type      TeamType `json:"type"`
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
