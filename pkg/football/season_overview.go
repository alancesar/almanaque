package football

type (
	// SeasonOverview is what a season's landing page shows: FIFA's aggregate
	// numbers next to the totals stored matches add up to.
	SeasonOverview struct {
		Season Season `json:"season"`
		// Stats is nil when FIFA's numbers for the season have not been
		// stored, which is not the same as a season with no goals.
		Stats *SeasonStats `json:"stats,omitempty"`
		// TotalAttendance sums the attendance of the stored matches. Like
		// SeasonStats.AvgAttendance, 0 on an old season means unrecorded.
		TotalAttendance uint `json:"total_attendance"`
		// Stages lists the season's stages in playing order.
		Stages []Stage `json:"stages"`
	}

	// KnockoutStage is one round of the bracket with its matches, in
	// MatchNumber order.
	KnockoutStage struct {
		Stage   Stage   `json:"stage"`
		Matches []Match `json:"matches"`
	}
)
