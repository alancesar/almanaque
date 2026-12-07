package entity

import "time"

type (
	// FailedEvent is the database row of an event parked after its handler
	// exhausted its retries.
	FailedEvent struct {
		EventID   string    `db:"event_id"`
		EventType string    `db:"event_type"`
		Payload   string    `db:"payload"`
		Reason    string    `db:"reason"`
		CreatedAt time.Time `db:"created_at"`
	}
)

// TableName returns the name of the table the row is stored in.
func (f FailedEvent) TableName() string {
	return "failed_event"
}
