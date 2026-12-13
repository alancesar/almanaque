package event

// SeasonStatsRecomputeRequested is the Type of the command published when an
// admin asks to recompute the statistics of a season.
const (
	SeasonStatsRecomputeRequested Type = "SEASON_STATS_RECOMPUTE_REQUESTED"
)

type (
	// SeasonStatsRecomputeRun is the payload carried by a
	// SeasonStatsRecomputeRequested command.
	SeasonStatsRecomputeRun struct {
		// RunID is the admin_job_run row the worker reports its result on.
		RunID    uint `json:"run_id"`
		SeasonID uint `json:"season_id"`
		Force    bool `json:"force"`
	}

	// SeasonStatsRecompute is the envelope published to request the recompute
	// of a season's statistics.
	SeasonStatsRecompute struct {
		Type    Type                    `json:"type"`
		Payload SeasonStatsRecomputeRun `json:"payload"`
	}
)
