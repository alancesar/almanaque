package event

import (
	"context"

	"github.com/ThreeDotsLabs/watermill/message"
)

type (
	FailedEventSaver interface {
		SaveFailedEvent(ctx context.Context, eventID, eventType, payload, reason string) error
	}

	FailedEventMiddleware struct {
		saver FailedEventSaver
	}
)

func NewFailedEventMiddleware(saver FailedEventSaver) *FailedEventMiddleware {
	return &FailedEventMiddleware{
		saver: saver,
	}
}

func (m FailedEventMiddleware) Middleware(h message.HandlerFunc) message.HandlerFunc {
	return func(msg *message.Message) ([]*message.Message, error) {
		producedMessages, err := h(msg)
		if err == nil {
			return producedMessages, nil
		}

		eventType := message.SubscribeTopicFromCtx(msg.Context())
		if saveErr := m.saver.SaveFailedEvent(msg.Context(), msg.UUID, eventType, string(msg.Payload), err.Error()); saveErr != nil {
			return nil, saveErr
		}

		return nil, nil
	}
}
