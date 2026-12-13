package event

import (
	"context"
	"errors"
	"testing"

	domainevent "fifa-dataset/pkg/event"
	"fifa-dataset/pkg/football"

	"github.com/ThreeDotsLabs/watermill/message"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
)

//nolint:paralleltest // the global TracerProvider is shared state.
func TestPublisher_InjectsTraceContext(t *testing.T) {
	recorder := useTracing(t)

	ctx, parent := otel.Tracer("test").Start(context.Background(), "request")
	fake := &fakeMessagePublisher{}

	if err := NewPublisher(fake).PublishSeasonSaved(ctx, football.Season{SeasonID: 255711}); err != nil {
		t.Fatal(err)
	}

	parent.End()

	traceparent := fake.metadata[0].Get("traceparent")
	if traceparent == "" {
		t.Fatal("traceparent missing from the message metadata")
	}

	var publish sdktrace.ReadOnlySpan

	for _, span := range recorder.Ended() {
		if span.Name() == "publish "+string(domainevent.SeasonSaved) {
			publish = span
		}
	}

	if publish == nil {
		t.Fatal("publish span not recorded")
	}

	if publish.Parent().SpanID() != parent.SpanContext().SpanID() {
		t.Error("publish span is not a child of the request span")
	}

	if publish.SpanKind() != trace.SpanKindProducer {
		t.Errorf("kind = %v, want producer", publish.SpanKind())
	}

	if want := publish.SpanContext().TraceID().String(); traceparent[3:35] != want {
		t.Errorf("traceparent trace id = %s, want %s", traceparent[3:35], want)
	}
}

//nolint:paralleltest // the global TracerProvider is shared state.
func TestTraceMiddleware_ContinuesPublisherTrace(t *testing.T) {
	recorder := useTracing(t)

	ctx, parent := otel.Tracer("test").Start(context.Background(), "request")
	fake := &fakeMessagePublisher{}

	if err := NewPublisher(fake).PublishSeasonSaved(ctx, football.Season{SeasonID: 255711}); err != nil {
		t.Fatal(err)
	}

	parent.End()

	msg := message.NewMessage("id", nil)
	msg.Metadata = fake.metadata[0]

	var inner trace.SpanContext

	handler := TraceMiddleware(func(msg *message.Message) ([]*message.Message, error) {
		inner = trace.SpanContextFromContext(msg.Context())

		return nil, nil
	})

	if _, err := handler(msg); err != nil {
		t.Fatal(err)
	}

	if inner.TraceID() != parent.SpanContext().TraceID() {
		t.Errorf("handler trace id = %s, want %s", inner.TraceID(), parent.SpanContext().TraceID())
	}

	var consume sdktrace.ReadOnlySpan

	for _, span := range recorder.Ended() {
		if span.SpanKind() == trace.SpanKindConsumer {
			consume = span
		}
	}

	if consume == nil {
		t.Fatal("consume span not recorded")
	}

	if consume.SpanContext().SpanID() != inner.SpanID() {
		t.Error("the handler does not run under the consume span")
	}

	if consume.Status().Code != codes.Unset {
		t.Errorf("status = %v, want unset", consume.Status().Code)
	}
}

//nolint:paralleltest // the global TracerProvider is shared state.
func TestTraceMiddleware_RecordsHandlerError(t *testing.T) {
	recorder := useTracing(t)
	boom := errors.New("boom")

	handler := TraceMiddleware(func(*message.Message) ([]*message.Message, error) { return nil, boom })

	if _, err := handler(message.NewMessage("id", nil)); !errors.Is(err, boom) {
		t.Fatalf("err = %v, want %v", err, boom)
	}

	spans := recorder.Ended()
	if len(spans) != 1 {
		t.Fatalf("got %d spans, want 1", len(spans))
	}

	if spans[0].Status().Code != codes.Error {
		t.Errorf("status = %v, want error", spans[0].Status().Code)
	}

	if spans[0].Parent().IsValid() {
		t.Error("a message without trace context should start a new trace")
	}
}

// useTracing installs a recording TracerProvider and the W3C propagator as the
// globals, so it cannot run in parallel.
func useTracing(t *testing.T) *tracetest.SpanRecorder {
	t.Helper()

	recorder := tracetest.NewSpanRecorder()
	previousProvider := otel.GetTracerProvider()
	previousPropagator := otel.GetTextMapPropagator()

	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder)))
	otel.SetTextMapPropagator(propagation.TraceContext{})

	t.Cleanup(func() {
		otel.SetTracerProvider(previousProvider)
		otel.SetTextMapPropagator(previousPropagator)
	})

	return recorder
}
