package event

// BroadcastsRefreshRequested is the Type of the command published when an
// admin asks to refresh a season's broadcasts.
const (
	BroadcastsRefreshRequested Type = "BROADCASTS_REFRESH_REQUESTED"
)

type (
	// BroadcastsRefreshRun is the payload carried by a BroadcastsRefreshRequested
	// command.
	BroadcastsRefreshRun struct {
		// RunID is the admin_job_run row the worker reports its result on.
		RunID    uint `json:"run_id"`
		SeasonID uint `json:"season_id"`
	}

	// BroadcastsRefresh is the envelope published to request the refresh of a
	// season's broadcasts.
	BroadcastsRefresh struct {
		Type    Type                 `json:"type"`
		Payload BroadcastsRefreshRun `json:"payload"`
	}
)
