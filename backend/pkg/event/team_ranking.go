package event

// TeamRankingsRefreshRequested is the Type of the command published when an
// admin asks to refresh FIFA's world rankings.
const (
	TeamRankingsRefreshRequested Type = "TEAM_RANKINGS_REFRESH_REQUESTED"
)

type (
	// TeamRankingsRefreshRun is the payload carried by a
	// TeamRankingsRefreshRequested command.
	TeamRankingsRefreshRun struct {
		// RunID is the admin_job_run row the worker reports its result on.
		RunID uint `json:"run_id"`
	}

	// TeamRankingsRefresh is the envelope published to request a refresh of
	// the world rankings.
	TeamRankingsRefresh struct {
		Type    Type                   `json:"type"`
		Payload TeamRankingsRefreshRun `json:"payload"`
	}
)
