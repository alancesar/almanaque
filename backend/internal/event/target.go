package event

import "github.com/ThreeDotsLabs/watermill/message"

// TargetMiddleware skips, by acking it, a message addressed to another handler.
// Every consumer group of a stream gets every message, so an event republished
// for the one handler that failed must not run the others again. A message
// without a target runs everywhere. Put it first, so a skipped message leaves
// no trace span.
func TargetMiddleware(h message.HandlerFunc) message.HandlerFunc {
	return func(msg *message.Message) ([]*message.Message, error) {
		target := msg.Metadata.Get(MetadataHandler)
		if target != "" && target != message.HandlerNameFromCtx(msg.Context()) {
			return nil, nil
		}

		return h(msg)
	}
}
