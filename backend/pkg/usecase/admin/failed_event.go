package admin

import (
	"context"
	"fmt"

	"almanaque/pkg/apperr"
	"almanaque/pkg/job"
)

const (
	// failedEventsLimit caps the listing: a FIFA outage can park one event per
	// match of a season.
	failedEventsLimit = 200
)

type (
	// FailedEventLister is what ListFailedEvents reads.
	FailedEventLister interface {
		ListFailedEvents(ctx context.Context, limit uint) (job.FailedEvents, error)
	}

	// FailedEventTaker hands a parked event to publish and removes it only when
	// publish succeeds.
	FailedEventTaker interface {
		TakeFailedEvent(ctx context.Context, eventID, handler string, publish func(job.FailedEvent) error) error
	}

	// FailedEventRepublisher sends a parked event back to its stream.
	FailedEventRepublisher interface {
		RepublishFailedEvent(ctx context.Context, event job.FailedEvent) error
	}

	// FailedEventDeleter is what DiscardFailedEvent writes.
	FailedEventDeleter interface {
		DeleteFailedEvent(ctx context.Context, eventID, handler string) error
	}

	// ListFailedEvents lists the events parked after their retries ran out.
	ListFailedEvents struct {
		r FailedEventLister
	}

	// RepublishFailedEvent sends a parked event back to the consumer it failed
	// in.
	RepublishFailedEvent struct {
		r FailedEventTaker
		p FailedEventRepublisher
	}

	// DiscardFailedEvent drops a parked event without running it again.
	DiscardFailedEvent struct {
		r FailedEventDeleter
	}
)

// NewListFailedEvents wires a ListFailedEvents from its repository.
func NewListFailedEvents(r FailedEventLister) *ListFailedEvents {
	return &ListFailedEvents{r: r}
}

// NewRepublishFailedEvent wires a RepublishFailedEvent from its repository and
// publisher.
func NewRepublishFailedEvent(r FailedEventTaker, p FailedEventRepublisher) *RepublishFailedEvent {
	return &RepublishFailedEvent{r: r, p: p}
}

// NewDiscardFailedEvent wires a DiscardFailedEvent from its repository.
func NewDiscardFailedEvent(r FailedEventDeleter) *DiscardFailedEvent {
	return &DiscardFailedEvent{r: r}
}

// Execute returns the newest parked events and how many there are in all.
func (uc ListFailedEvents) Execute(ctx context.Context) (job.FailedEvents, error) {
	return uc.r.ListFailedEvents(ctx, failedEventsLimit)
}

// Execute republishes the event identified by eventID and handler; handler is
// empty for an event parked before it was recorded. The event stays parked when
// publishing fails. A missing eventID returns an error wrapping
// apperr.ErrInvalidInput and an event that is not parked one wrapping
// apperr.ErrRecordNotFound.
func (uc RepublishFailedEvent) Execute(ctx context.Context, eventID, handler string) error {
	if eventID == "" {
		return fmt.Errorf("%w: event ID is required", apperr.ErrInvalidInput)
	}

	return uc.r.TakeFailedEvent(ctx, eventID, handler, func(event job.FailedEvent) error {
		return uc.p.RepublishFailedEvent(ctx, event)
	})
}

// Execute drops the event identified by eventID and handler. A missing eventID
// returns an error wrapping apperr.ErrInvalidInput and an event that is not
// parked one wrapping apperr.ErrRecordNotFound.
func (uc DiscardFailedEvent) Execute(ctx context.Context, eventID, handler string) error {
	if eventID == "" {
		return fmt.Errorf("%w: event ID is required", apperr.ErrInvalidInput)
	}

	return uc.r.DeleteFailedEvent(ctx, eventID, handler)
}
