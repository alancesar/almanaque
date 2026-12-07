package football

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
)
