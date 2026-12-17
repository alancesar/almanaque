package job

import (
	"time"

	"almanaque/pkg/football"
)

type (
	// TeamRankingsResult is what a ranking refresh run stored: how many teams
	// of each gender.
	TeamRankingsResult struct {
		Male   uint `json:"male"`
		Female uint `json:"female"`
	}

	// GenderRanking summarises the rankings stored for one gender.
	GenderRanking struct {
		Gender football.Gender `json:"gender"`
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
		LastRun *Run `json:"last_run"`
	}
)
