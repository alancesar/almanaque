package football

// TeamType values. Numbering and names follow FIFA's swagger spec exactly
// (docs/swagger_v1.json, Team.Type).
const (
	Club            TeamType = 0
	National        TeamType = 1
	UnknownTeamType TeamType = 2
	Other           TeamType = 3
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
		AgeType   AgeType  `json:"age_type"`
	}

	// TeamFilter narrows stored teams. Optional fields are pointers because
	// TeamType 0 is Club, a real value, and they combine with AND.
	TeamFilter struct {
		Gender  *Gender   `json:"gender,omitempty"`
		Type    *TeamType `json:"type,omitempty"`
		AgeType *AgeType  `json:"age_type,omitempty"`
	}
)

func (t TeamType) String() string {
	switch t {
	case Club:
		return "Club"
	case National:
		return "National"
	case Other:
		return "Other"
	default:
		return "Unknown"
	}
}

// ParseTeamType is the inverse of TeamType.String: it maps FIFA's name for a value back to the
// TeamType, returning UnknownTeamType for a name it does not recognise.
func ParseTeamType(s string) TeamType {
	switch s {
	case "Club":
		return Club
	case "National":
		return National
	case "Other":
		return Other
	default:
		return UnknownTeamType
	}
}
