package fifa

import (
	"time"

	"fifa-dataset/pkg/football"
)

type (
	// RankingResponse is one team's line of FIFA's approved world ranking. It
	// carries neither the schedule nor the date of the publication: those come
	// from the ranking schedules.
	RankingResponse struct {
		IDTeam       string  `json:"IdTeam"`
		IDCountry    string  `json:"IdCountry"`
		Gender       uint    `json:"Gender"`
		Rank         uint    `json:"Rank"`
		TotalPoints  float64 `json:"TotalPoints"`
		RatedMatches uint    `json:"RatedMatches"`
	}

	// RankingScheduleResponse is one publication date of FIFA's world ranking.
	RankingScheduleResponse struct {
		IDRankingSchedule string    `json:"IdRankingSchedule"`
		OfficialDate      time.Time `json:"OfficialDate"`
		VisibilityDate    time.Time `json:"VisibilityDate"`
	}
)

// ToDomain maps the response to its domain entity; PublishedAt is left for the
// caller, which knows the publication.
func (rr RankingResponse) ToDomain() football.TeamRanking {
	return football.TeamRanking{
		TeamID:       stringToUint(rr.IDTeam),
		CountryCode:  rr.IDCountry,
		Gender:       football.Gender(rr.Gender),
		Rank:         rr.Rank,
		Points:       rr.TotalPoints,
		RatedMatches: rr.RatedMatches,
	}
}
