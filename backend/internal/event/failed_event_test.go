package event

import (
	"context"
	"errors"
	"strings"
	"testing"

	internalmetrics "fifa-dataset/internal/metrics"

	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

type (
	fakeFailedEventSaver struct {
		saved []struct{ eventID, eventType, payload, reason string }
		err   error
	}
)

func (f *fakeFailedEventSaver) SaveFailedEvent(_ context.Context, eventID, eventType, payload, reason string) error {
	if f.err != nil {
		return f.err
	}

	f.saved = append(f.saved, struct{ eventID, eventType, payload, reason string }{eventID, eventType, payload, reason})
	return nil
}

func TestFailedEventMiddleware_PassesSuccessThrough(t *testing.T) {
	t.Parallel()

	msg := message.NewMessage("uuid-1", []byte(`{"type":"SEASON_SAVED"}`))

	saver := &fakeFailedEventSaver{}
	counter := internalmetrics.NewParkedEventsCounter()
	produced := []*message.Message{message.NewMessage("out", nil)}

	h := NewFailedEventMiddleware(saver, counter).Middleware(func(*message.Message) ([]*message.Message, error) {
		return produced, nil
	})

	got, err := h(msg)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != produced[0] {
		t.Errorf("produced = %v, want %v", got, produced)
	}
	if len(saver.saved) != 0 {
		t.Errorf("saved = %+v, want none", saver.saved)
	}
	if n := testutil.CollectAndCount(counter); n != 0 {
		t.Errorf("counter series = %d, want 0", n)
	}
}

func TestFailedEventMiddleware_ParksFailedEvent(t *testing.T) {
	t.Parallel()

	msg := message.NewMessage("uuid-1", []byte(`{"type":"SEASON_SAVED"}`))

	saver := &fakeFailedEventSaver{}
	counter := internalmetrics.NewParkedEventsCounter()

	h := NewFailedEventMiddleware(saver, counter).Middleware(func(*message.Message) ([]*message.Message, error) {
		return nil, errors.New("handler failed")
	})

	got, err := h(msg)
	if err != nil {
		t.Fatalf("want nil error (ack), got %v", err)
	}
	if got != nil {
		t.Errorf("produced = %v, want none", got)
	}

	if len(saver.saved) != 1 {
		t.Fatalf("saved = %+v, want one record", saver.saved)
	}
	if saver.saved[0].eventID != "uuid-1" || saver.saved[0].reason != "handler failed" {
		t.Errorf("saved record = %+v", saver.saved[0])
	}

	if v := testutil.ToFloat64(counter.WithLabelValues("")); v != 1 {
		t.Errorf("parked counter = %v, want 1", v)
	}
}

func TestFailedEventMiddleware_NacksWhenParkingFails(t *testing.T) {
	t.Parallel()

	msg := message.NewMessage("uuid-1", []byte(`{"type":"SEASON_SAVED"}`))

	saver := &fakeFailedEventSaver{err: errors.New("db down")}
	counter := internalmetrics.NewParkedEventsCounter()

	h := NewFailedEventMiddleware(saver, counter).Middleware(func(*message.Message) ([]*message.Message, error) {
		return nil, errors.New("handler failed")
	})

	_, err := h(msg)
	if err == nil {
		t.Fatal("want error, got nil")
	}
	if !strings.Contains(err.Error(), "handler failed") || !strings.Contains(err.Error(), "db down") {
		t.Errorf("err = %v, want both the handler and save errors", err)
	}

	if n := testutil.CollectAndCount(counter); n != 0 {
		t.Errorf("counter series = %d, want 0", n)
	}
}
