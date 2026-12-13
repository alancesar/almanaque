package event

import (
	"context"
	"log/slog"
	"strconv"

	domainevent "fifa-dataset/pkg/event"
	"fifa-dataset/pkg/football"

	"github.com/ThreeDotsLabs/watermill/message"
)

type (
	// StepStore records the progress of the steps of an ingestion run.
	StepStore interface {
		MarkStepRunning(ctx context.Context, runID, seasonID uint, step string) error
		RecordStepError(ctx context.Context, runID, seasonID uint, step, reason string) error
		MarkStepDone(ctx context.Context, runID, seasonID uint, step string) error
		MarkStepFailed(ctx context.Context, runID, seasonID uint, step, reason string) error
	}

	// StepTracker reports the handlers of the season chain on the ingestion run
	// their messages belong to. A message without a run, or a handler that is not
	// a season step, is not tracked. Tracking never fails the handler: a store
	// error is logged and the event goes on.
	StepTracker struct {
		store  StepStore
		logger *slog.Logger
		// handlerName reads the name of the handler a message is delivered to;
		// the router puts it in the context.
		handlerName func(ctx context.Context) string
	}
)

// NewStepTracker returns a StepTracker that records steps in store.
func NewStepTracker(store StepStore, logger *slog.Logger) *StepTracker {
	return &StepTracker{
		store:       store,
		logger:      logger,
		handlerName: message.HandlerNameFromCtx,
	}
}

// Middleware wraps h: it hands the message's run to the handler's context so
// what the handler publishes carries it, and records each attempt of a season
// step. Put it inside the retry middleware, so every attempt is seen.
func (t StepTracker) Middleware(h message.HandlerFunc) message.HandlerFunc {
	return func(msg *message.Message) ([]*message.Message, error) {
		runID := metadataUint(msg, MetadataRunID)
		if runID == 0 {
			return h(msg)
		}

		msg.SetContext(domainevent.WithRunID(msg.Context(), runID))

		step, seasonID, ok := t.stepOf(msg)
		if !ok {
			return h(msg)
		}

		t.report(msg.Context(), "mark step running", t.store.MarkStepRunning(msg.Context(), runID, seasonID, step))

		produced, err := h(msg)
		if err != nil {
			t.report(msg.Context(), "record step error", t.store.RecordStepError(msg.Context(), runID, seasonID, step, err.Error()))

			return produced, err
		}

		t.report(msg.Context(), "mark step done", t.store.MarkStepDone(msg.Context(), runID, seasonID, step))

		return produced, nil
	}
}

// Parked marks the step of msg as failed: its handler exhausted the retries
// and the event was parked.
func (t StepTracker) Parked(msg *message.Message, reason string) {
	runID := metadataUint(msg, MetadataRunID)
	if runID == 0 {
		return
	}

	if step, seasonID, ok := t.stepOf(msg); ok {
		t.report(msg.Context(), "mark step failed", t.store.MarkStepFailed(msg.Context(), runID, seasonID, step, reason))
	}
}

func (t StepTracker) stepOf(msg *message.Message) (step string, seasonID uint, ok bool) {
	step = t.handlerName(msg.Context())
	seasonID = metadataUint(msg, MetadataSeasonID)

	return step, seasonID, seasonID != 0 && football.IsIngestionStep(step)
}

func (t StepTracker) report(ctx context.Context, action string, err error) {
	if err != nil {
		t.logger.ErrorContext(ctx, "track ingestion step", "action", action, "error", err)
	}
}

func metadataUint(msg *message.Message, key string) uint {
	value, err := strconv.ParseUint(msg.Metadata.Get(key), 10, 64)
	if err != nil {
		return 0
	}

	return uint(value)
}
