package event

// IngestionRequested is the Type of the command published when a user asks to
// ingest a competition.
const (
	IngestionRequested Type = "INGESTION_REQUESTED"
)

type (
	// CompetitionIngestion is the payload carried by an IngestionRequested
	// command.
	CompetitionIngestion struct {
		// RunID is the admin_job_run row the ingestion reports on.
		RunID         uint `json:"run_id"`
		CompetitionID uint `json:"competition_id"`
	}

	// Competition is the envelope published to request ingestion of a
	// competition.
	Competition struct {
		Type    Type                 `json:"type"`
		Payload CompetitionIngestion `json:"payload"`
	}
)
