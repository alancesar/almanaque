package model

import "time"

type (
	FailedEvent struct {
		EventID   string `gorm:"primarykey"`
		EventType string
		Payload   string
		Reason    string
		CreatedAt time.Time
	}
)

func (f FailedEvent) TableName() string {
	return "failed_event"
}
