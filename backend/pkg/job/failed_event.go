package job

import "time"

type (
	// FailedEvent is an event parked after one of its consumers exhausted the
	// retries. EventID and Handler identify it: every consumer of a stream gets
	// the same event, and each can fail on its own.
	FailedEvent struct {
		EventID string `json:"event_id"`
		// EventType is also the stream the event arrived on.
		EventType string `json:"event_type"`
		// Handler is the consumer that failed; empty for an event parked before
		// it was recorded.
		Handler   string    `json:"handler"`
		Reason    string    `json:"reason"`
		Payload   string    `json:"payload"`
		CreatedAt time.Time `json:"created_at"`
		// Metadata is what the message carried besides the payload, such as the
		// ingestion run it belongs to.
		Metadata map[string]string `json:"-"`
	}

	// FailedEvents is the newest parked events and how many there are in all.
	FailedEvents struct {
		Total  uint          `json:"total"`
		Events []FailedEvent `json:"events"`
	}
)
