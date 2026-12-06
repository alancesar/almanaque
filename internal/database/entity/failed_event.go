package entity

import "time"

type (
	FailedEvent struct {
		EventID   string    `db:"event_id"`
		EventType string    `db:"event_type"`
		Payload   string    `db:"payload"`
		Reason    string    `db:"reason"`
		CreatedAt time.Time `db:"created_at"`
	}
)

func (f FailedEvent) TableName() string {
	return "failed_event"
}
