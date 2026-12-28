package entity

import (
	"encoding/json"
	"fmt"
	"time"

	"almanaque/pkg/job"
)

type (
	// FailedEvent is the database row of an event parked after its handler
	// exhausted its retries.
	FailedEvent struct {
		EventID   string    `db:"event_id"`
		EventType string    `db:"event_type"`
		Handler   string    `db:"handler"`
		Metadata  []byte    `db:"metadata"`
		Payload   string    `db:"payload"`
		Reason    string    `db:"reason"`
		CreatedAt time.Time `db:"created_at"`
	}
)

// ToDomain maps the row to its domain entity.
func (e FailedEvent) ToDomain() (job.FailedEvent, error) {
	var metadata map[string]string
	if err := json.Unmarshal(e.Metadata, &metadata); err != nil {
		return job.FailedEvent{}, fmt.Errorf("decode metadata of failed event %s: %w", e.EventID, err)
	}

	return job.FailedEvent{
		EventID:   e.EventID,
		EventType: e.EventType,
		Handler:   e.Handler,
		Metadata:  metadata,
		Payload:   e.Payload,
		Reason:    e.Reason,
		CreatedAt: e.CreatedAt,
	}, nil
}
