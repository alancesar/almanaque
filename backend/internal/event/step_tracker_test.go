package event

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"testing"

	domainevent "fifa-dataset/pkg/event"
	"fifa-dataset/pkg/football"

	"github.com/ThreeDotsLabs/watermill/message"
)

type (
	fakeStepStore struct {
		calls []string
		err   error
	}

	// handlerKey is where the tests keep the handler name the router would put
	// in the context.
	handlerKey struct{}
)

func newStepTrackerWith(store StepStore) *StepTracker {
	tracker := NewStepTracker(store, slog.New(slog.NewTextHandler(io.Discard, nil)))
	tracker.handlerName = func(ctx context.Context) string {
		name, _ := ctx.Value(handlerKey{}).(string)

		return name
	}

	return tracker
}

func (f *fakeStepStore) MarkStepRunning(_ context.Context, runID, seasonID uint, step string) error {
	return f.record("running", runID, seasonID, step, "")
}

func (f *fakeStepStore) RecordStepError(_ context.Context, runID, seasonID uint, step, reason string) error {
	return f.record("error", runID, seasonID, step, reason)
}

func (f *fakeStepStore) MarkStepDone(_ context.Context, runID, seasonID uint, step string) error {
	return f.record("done", runID, seasonID, step, "")
}

func (f *fakeStepStore) MarkStepFailed(_ context.Context, runID, seasonID uint, step, reason string) error {
	return f.record("failed", runID, seasonID, step, reason)
}

func (f *fakeStepStore) record(action string, runID, seasonID uint, step, reason string) error {
	f.calls = append(f.calls, fmt.Sprintf("%s %d/%d/%s %s", action, runID, seasonID, step, reason))

	return f.err
}

func TestStepTracker_Middleware(t *testing.T) {
	t.Parallel()

	meta := map[string]string{MetadataRunID: "9", MetadataSeasonID: "255711"}

	t.Run("marks a successful step running then done", func(t *testing.T) {
		t.Parallel()

		store := &fakeStepStore{}
		h := newStepTrackerWith(store).Middleware(func(*message.Message) ([]*message.Message, error) { return nil, nil })

		if _, err := h(stepMessage(football.StepStages, meta)); err != nil {
			t.Fatal(err)
		}

		want := []string{
			"running 9/255711/" + football.StepStages + " ",
			"done 9/255711/" + football.StepStages + " ",
		}
		if fmt.Sprint(store.calls) != fmt.Sprint(want) {
			t.Errorf("calls = %q, want %q", store.calls, want)
		}
	})

	t.Run("records the error of a failed attempt and returns it", func(t *testing.T) {
		t.Parallel()

		store := &fakeStepStore{}
		wantErr := errors.New("fifa down")
		h := newStepTrackerWith(store).Middleware(func(*message.Message) ([]*message.Message, error) { return nil, wantErr })

		if _, err := h(stepMessage(football.StepStages, meta)); !errors.Is(err, wantErr) {
			t.Fatalf("err = %v, want %v", err, wantErr)
		}

		want := "error 9/255711/" + football.StepStages + " fifa down"
		if got := store.calls[len(store.calls)-1]; got != want {
			t.Errorf("last call = %q, want %q", got, want)
		}
	})

	t.Run("hands the run to the handler context", func(t *testing.T) {
		t.Parallel()

		var got uint

		h := newStepTrackerWith(&fakeStepStore{}).Middleware(func(msg *message.Message) ([]*message.Message, error) {
			got = domainevent.RunIDFrom(msg.Context())

			return nil, nil
		})

		// A match handler is not a season step but still propagates the run.
		if _, err := h(stepMessage("fetch_match_details_on_match_saved", map[string]string{MetadataRunID: "9"})); err != nil {
			t.Fatal(err)
		}

		if got != 9 {
			t.Errorf("run in context = %d, want 9", got)
		}
	})

	t.Run("does not track a message without a run or a handler that is not a step", func(t *testing.T) {
		t.Parallel()

		store := &fakeStepStore{}
		h := newStepTrackerWith(store).Middleware(func(*message.Message) ([]*message.Message, error) { return nil, nil })

		for _, msg := range []*message.Message{
			stepMessage(football.StepStages, map[string]string{MetadataSeasonID: "255711"}),
			stepMessage("fetch_match_details_on_match_saved", meta),
		} {
			if _, err := h(msg); err != nil {
				t.Fatal(err)
			}
		}

		if len(store.calls) != 0 {
			t.Errorf("calls = %q, want none", store.calls)
		}
	})

	t.Run("a store failure does not fail the handler", func(t *testing.T) {
		t.Parallel()

		h := newStepTrackerWith(&fakeStepStore{err: errors.New("db down")}).Middleware(
			func(*message.Message) ([]*message.Message, error) { return nil, nil })

		if _, err := h(stepMessage(football.StepStages, meta)); err != nil {
			t.Errorf("err = %v, want nil", err)
		}
	})
}

func TestStepTracker_Parked(t *testing.T) {
	t.Parallel()

	store := &fakeStepStore{}
	tracker := newStepTrackerWith(store)

	tracker.Parked(stepMessage(football.StepSquads, map[string]string{MetadataRunID: "9", MetadataSeasonID: "255711"}), "boom")
	tracker.Parked(stepMessage(football.StepSquads, map[string]string{MetadataSeasonID: "255711"}), "no run")

	want := []string{"failed 9/255711/" + football.StepSquads + " boom"}
	if fmt.Sprint(store.calls) != fmt.Sprint(want) {
		t.Errorf("calls = %q, want %q", store.calls, want)
	}
}

func stepMessage(handler string, metadata map[string]string) *message.Message {
	msg := message.NewMessage("id", nil)
	for key, value := range metadata {
		msg.Metadata.Set(key, value)
	}

	msg.SetContext(context.WithValue(msg.Context(), handlerKey{}, handler))

	return msg
}
