package fifa

import (
	"time"

	"almanaque/pkg/football"
)

type (
	// TeamCoachResponse is FIFA's team coach payload, from
	// GET /coaches/season/{idSeason}. It carries no season: the caller knows
	// it. PictureUrl and ThumbnailUrl are null for every coach.
	TeamCoachResponse struct {
		IDTeam    string          `json:"IdTeam"`
		IDCoach   string          `json:"IdCoach"`
		Name      LocalizedString `json:"Name"`
		BirthDate time.Time       `json:"BirthDate"`
		Role      uint            `json:"Role"`
		IDCountry string          `json:"IdCountry"`
		JoinDate  time.Time       `json:"JoinDate"`
	}
)

// ToDomain maps the response to its domain entity, for the season it was
// listed in.
func (cr TeamCoachResponse) ToDomain(seasonID uint) football.Coach {
	return football.Coach{
		CoachID:     stringToUint(cr.IDCoach),
		SeasonID:    seasonID,
		TeamID:      stringToUint(cr.IDTeam),
		Name:        cr.Name.Value(),
		BirthDate:   cr.BirthDate,
		CountryCode: cr.IDCountry,
		Role:        football.CoachRole(cr.Role),
		JoinDate:    cr.JoinDate,
	}
}
