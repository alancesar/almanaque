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
		CompetitionID uint `json:"competition_id"`
	}

	// Competition is the envelope published to request ingestion of a
	// competition.
	Competition struct {
		Type    Type                 `json:"type"`
		Payload CompetitionIngestion `json:"payload"`
	}
)
