package football

// Gender values. Numbering and names follow FIFA's swagger spec exactly
// (docs/swagger_v1.json, Competition.Gender). FIFA's unknown sits at 9999
// rather than 0.
const (
	Male          Gender = 1
	Female        Gender = 2
	UnknownGender Gender = 9999
)

type (
	// Gender is the gender a competition or team plays in. FIFA numbers this
	// from 1, so a zero Gender means absent rather than Male.
	Gender uint

	// Competition is a recurring tournament — the FIFA World Cup
	// (competition 17), not any single edition of it. A Season is one edition.
	Competition struct {
		CompetitionID uint   `json:"competition_id"`
		Name          string `json:"name"`
		Gender        Gender
	}

	// CompetitionSummary is a Competition with the headline numbers a listing
	// shows. Goals counts every goal on a scoreboard, own goals included, and
	// leaves out the kicks of a penalty shootout.
	CompetitionSummary struct {
		Competition
		Seasons uint `json:"seasons"`
		Matches uint `json:"matches"`
		Goals   uint `json:"goals"`
	}

	// Season is one edition of a Competition: the 2026 World Cup
	// (season 285023) rather than the World Cup itself. Stages, groups,
	// matches, squads and referees all hang off a season, not a competition.
	Season struct {
		SeasonID      uint   `json:"season_id"`
		CompetitionID uint   `json:"competition_id"`
		Name          string `json:"name"`
		// Abbreviation is FIFA's short code for the season, e.g. "FWC 2026".
		Abbreviation string `json:"abbreviation"`
		// HostTeams holds the national side(s) hosting the season — three of
		// them for the 2026 World Cup. Empty when a competition has no host.
		HostTeams []uint `json:"host_teams"`
		// Members lists the association codes taking part, e.g. "USA".
		Members []string `json:"members"`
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

// ParseGender is the inverse of Gender.String: it maps FIFA's name for a value back to the
// Gender, returning UnknownGender for a name it does not recognise.
func ParseGender(s string) Gender {
	switch s {
	case "Male":
		return Male
	case "Female":
		return Female
	default:
		return UnknownGender
	}
}
