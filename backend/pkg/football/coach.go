package football

import "time"

// CoachRole values. Numbering follows FIFA's swagger spec
// (docs/swagger_v1.json, TeamCoach.Role); FIFA's 9999 is its own "unknown" and
// reads as Unknown here, like any other number the spec does not list.
const (
	Manager          CoachRole = 0
	AssistantManager CoachRole = 1
)

type (
	// CoachRole is what a coach does for a team. FIFA's 0 is the manager, a real
	// and meaningful zero, so an absent CoachRole reads as a manager.
	CoachRole uint

	// Coach is a team's coach in one season, from GET /coaches/season/{idSeason}.
	// The list carries the manager and the assistants: the 2022 World Cup has 32
	// managers and 85 assistants.
	Coach struct {
		CoachID  uint   `json:"coach_id"`
		SeasonID uint   `json:"season_id"`
		TeamID   uint   `json:"team_id"`
		Name     string `json:"name"`
		// BirthDate is the zero time when FIFA has none.
		BirthDate   time.Time `json:"birth_date"`
		CountryCode string    `json:"country_code"`
		Role        CoachRole `json:"role"`
		// JoinDate is the zero time when FIFA has none, which is always the case in
		// the World Cup editions checked.
		JoinDate time.Time `json:"join_date"`
	}
)

func (r CoachRole) String() string {
	switch r {
	case Manager:
		return "Manager"
	case AssistantManager:
		return "AssistantManager"
	default:
		return "Unknown"
	}
}
