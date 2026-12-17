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
)
