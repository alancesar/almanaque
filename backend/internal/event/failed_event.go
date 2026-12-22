package event

import (
	"context"
	"errors"

	"almanaque/pkg/job"

	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/prometheus/client_golang/prometheus"
)

type (
	// FailedEventSaver persists events whose handler exhausted its retries.
	FailedEventSaver interface {
		SaveFailedEvent(ctx context.Context, event job.FailedEvent) error
	}

	// ParkedObserver is told about every event parked, with the reason.
	ParkedObserver interface {
		Parked(msg *message.Message, reason string)
	}

	// FailedEventMiddleware parks events whose handler failed, so a poison
	// message is acked instead of stalling its queue.
	FailedEventMiddleware struct {
		saver    FailedEventSaver
		parked   *prometheus.CounterVec
		observer ParkedObserver
	}
)

// NewFailedEventMiddleware returns a middleware that parks failed events
// through saver and counts them in parked.
func NewFailedEventMiddleware(saver FailedEventSaver, parked *prometheus.CounterVec) *FailedEventMiddleware {
	return &FailedEventMiddleware{
		saver:  saver,
		parked: parked,
	}
}

// WithObserver returns the middleware also telling observer about each event it
// parks.
func (m FailedEventMiddleware) WithObserver(observer ParkedObserver) *FailedEventMiddleware {
	m.observer = observer

	return &m
}

// Middleware wraps h: when h fails, the event is saved as failed and acked; if
// saving fails too, both errors are returned so the message is nacked.
func (m FailedEventMiddleware) Middleware(h message.HandlerFunc) message.HandlerFunc {
	return func(msg *message.Message) ([]*message.Message, error) {
		producedMessages, err := h(msg)
		if err == nil {
			return producedMessages, nil
		}

		eventType := message.SubscribeTopicFromCtx(msg.Context())
		if saveErr := m.saver.SaveFailedEvent(msg.Context(), job.FailedEvent{
			EventID:   msg.UUID,
			EventType: eventType,
			Handler:   message.HandlerNameFromCtx(msg.Context()),
			Metadata:  msg.Metadata,
			Payload:   string(msg.Payload),
			Reason:    err.Error(),
		}); saveErr != nil {
			// Keep the original cause alongside the save failure: the message
			// nacks and redelivers, and losing err here would make the
			// eventual park (or the logs) blame the wrong thing.
			return nil, errors.Join(err, saveErr)
		}

		m.parked.WithLabelValues(eventType).Inc()

		if m.observer != nil {
			m.observer.Parked(msg, err.Error())
		}

		return nil, nil
	}
}
