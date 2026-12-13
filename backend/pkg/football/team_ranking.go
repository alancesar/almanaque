package football

import "time"

type (
	// TeamRanking is a national team's place in FIFA's world ranking at one
	// publication.
	TeamRanking struct {
		TeamID      uint   `json:"team_id"`
		CountryCode string `json:"country_code"`
		Gender      Gender `json:"gender"`
		// Rank is 0 for a team FIFA lists with points but without a position.
		Rank         uint    `json:"rank"`
		Points       float64 `json:"points"`
		RatedMatches uint    `json:"rated_matches"`
		// PublishedAt is the official date of the publication; FIFA's approved
		// ranking does not carry it, so it comes from the ranking schedule.
		PublishedAt time.Time `json:"published_at"`
	}

	// TeamRankingsResult is what a ranking refresh run stored: how many teams
	// of each gender.
	TeamRankingsResult struct {
		Male   uint `json:"male"`
		Female uint `json:"female"`
	}

	// GenderRanking summarises the rankings stored for one gender.
	GenderRanking struct {
		Gender Gender `json:"gender"`
		// Teams counts the teams in the latest publication; PublishedAt is the
		// date of that publication, zero when nothing is stored.
		Teams       uint      `json:"teams"`
		PublishedAt time.Time `json:"published_at"`
	}

	// TeamRankingsStatus is the state of the stored rankings and of the last
	// refresh run, as the admin lists it.
	TeamRankingsStatus struct {
		Genders []GenderRanking `json:"genders"`
		// LastRun is nil when no refresh was ever requested.
		LastRun *JobRun `json:"last_run"`
	}
)
