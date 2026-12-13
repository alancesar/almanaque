package event

import (
	"github.com/ThreeDotsLabs/watermill/message"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

const (
	tracerName      = "fifa-dataset/event"
	messagingSystem = "redis_streams"
)

// TraceMiddleware continues, in the worker, the trace of whoever published the
// message: it reads the context the Publisher put in the message metadata and
// wraps the handler in a consumer span, so everything the handler does (SQL,
// FIFA calls, the events it publishes) hangs under it. Put it first, outside
// the retry, so one span covers every attempt and the final error.
func TraceMiddleware(h message.HandlerFunc) message.HandlerFunc {
	return func(msg *message.Message) ([]*message.Message, error) {
		ctx := otel.GetTextMapPropagator().Extract(msg.Context(), propagation.MapCarrier(msg.Metadata))
		topic := message.SubscribeTopicFromCtx(ctx)

		ctx, span := otel.Tracer(tracerName).Start(ctx, "consume "+topic,
			trace.WithSpanKind(trace.SpanKindConsumer),
			trace.WithAttributes(
				attribute.String("messaging.system", messagingSystem),
				attribute.String("messaging.destination.name", topic),
				attribute.String("messaging.message.id", msg.UUID),
				attribute.String("messaging.handler", message.HandlerNameFromCtx(ctx)),
			),
		)
		defer span.End()

		msg.SetContext(ctx)

		produced, err := h(msg)
		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
		}

		return produced, err
	}
}
