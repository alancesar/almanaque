package football

import "time"

type (
	// StadiumSummary is a stadium a season played matches at, with where it
	// is and how many people came. Matches without a stadium are left out.
	StadiumSummary struct {
		Stadium
		CityName    string `json:"city_name"`
		CountryCode string `json:"country_code"`
		CountryName string `json:"country_name"`
		Matches     uint   `json:"matches"`
		// TotalAttendance sums the attendance of the stadium's matches;
		// AverageAttendance is that total over the matches, rounded.
		TotalAttendance   uint `json:"total_attendance"`
		AverageAttendance uint `json:"average_attendance"`
	}

	// StadiumSeason is a season a stadium hosted matches in, with how many.
	StadiumSeason struct {
		SeasonID        uint      `json:"season_id"`
		CompetitionID   uint      `json:"competition_id"`
		Name            string    `json:"name"`
		StartDate       time.Time `json:"start_date"`
		Matches         uint      `json:"matches"`
		TotalAttendance uint      `json:"total_attendance"`
	}

	// StadiumDetails is a stadium with where it is, every match it hosted
	// across seasons, and the seasons those matches belong to, oldest first.
	// A stadium that hosted nothing has no seasons.
	StadiumDetails struct {
		StadiumSummary
		Seasons []StadiumSeason `json:"seasons"`
	}
)
