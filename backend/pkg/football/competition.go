package football

import "time"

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
		CompetitionID uint    `json:"competition_id"`
		Name          string  `json:"name"`
		Gender        Gender  `json:"gender"`
		AgeType       AgeType `json:"age_type"`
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

	// AvailableCompetition is a FIFA competition that can be selected for
	// ingestion, enriched with whether it is already stored locally.
	AvailableCompetition struct {
		Competition
		Ingested bool `json:"ingested"`
		Seasons  uint `json:"seasons"`
		// LastRun is the competition's latest ingestion run, with the progress
		// per season; nil when it was never ingested through the admin.
		LastRun *IngestionRun `json:"last_run"`
	}

	// SeasonSummary is a Season with the headline facts a listing shows. The
	// embedded Season's HostTeams and Members are not stored, so they come
	// back empty.
	SeasonSummary struct {
		Season
		// Champion is the team that won the season's last knockout match. Nil
		// while the season is unfinished, or when it has no knockout stage.
		Champion *Team `json:"champion"`
		// Hosts are the countries holding the season's matches, the one with
		// the most matches first. Empty when no match has a stadium.
		Hosts []Country `json:"hosts"`
		// Upcoming is true while the season has not started: its calendar is
		// published but nothing has been played.
		Upcoming bool `json:"upcoming"`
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
		// StartDate and EndDate bound the season, from its first kick-off to
		// its last day.
		StartDate time.Time `json:"start_date"`
		EndDate   time.Time `json:"end_date"`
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
