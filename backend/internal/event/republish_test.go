package event

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	internalmetrics "almanaque/internal/metrics"
	domainevent "almanaque/pkg/event"
	"almanaque/pkg/football"
	"almanaque/pkg/job"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/ThreeDotsLabs/watermill/pubsub/gochannel"
)

type (
	parkedChan chan job.FailedEvent

	// handled counts the messages each handler processed and the run they carried.
	handled struct {
		mu   sync.Mutex
		runs map[string][]string
	}
)

func (c parkedChan) SaveFailedEvent(_ context.Context, event job.FailedEvent) error {
	c <- event

	return nil
}

func (h *handled) add(name, runID string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.runs[name] = append(h.runs[name], runID)
}

func (h *handled) count(name string) int {
	h.mu.Lock()
	defer h.mu.Unlock()

	return len(h.runs[name])
}

// Every consumer of a stream gets a republished event, so the real router is
// what shows that only the one that failed runs it again.
func TestRepublishFailedEvent_RunsOnlyTheHandlerThatFailed(t *testing.T) {
	t.Parallel()

	pubsub := gochannel.NewGoChannel(gochannel.Config{}, watermill.NopLogger{})
	parked := make(parkedChan, 4)
	seen := &handled{runs: map[string][]string{}}
	router := runFailingRouter(t, pubsub, parked, seen)
	publisher := NewPublisher(pubsub)

	if err := publisher.PublishMatchesFetched(domainevent.WithRunID(t.Context(), 9), football.Season{SeasonID: 255711}); err != nil {
		t.Fatal(err)
	}

	// Both failures of the same event are parked, each with its handler.
	first := map[string]job.FailedEvent{}

	for range 2 {
		event := receiveParked(t, parked)
		first[event.Handler] = event
	}

	standings, ok := first["standings"]
	if _, both := first["coaches"]; !ok || !both {
		t.Fatalf("parked = %+v, want standings and coaches", first)
	}

	if err := publisher.RepublishFailedEvent(t.Context(), standings); err != nil {
		t.Fatal(err)
	}

	again := receiveParked(t, parked)
	if again.Handler != "standings" || again.EventType != string(domainevent.MatchesFetched) {
		t.Errorf("parked again = %+v, want standings on %s", again, domainevent.MatchesFetched)
	}

	if again.EventID == standings.EventID {
		t.Error("republished under the same event ID, want a new message")
	}

	if again.Metadata[MetadataRunID] != "9" || again.Metadata[MetadataSeasonID] != "255711" {
		t.Errorf("metadata = %v, want the run and season it had", again.Metadata)
	}

	// Closing waits for the other handlers to skip the message.
	if err := router.Close(); err != nil {
		t.Fatal(err)
	}

	for name, want := range map[string]int{"standings": 2, "coaches": 1, "awards": 1} {
		if got := seen.count(name); got != want {
			t.Errorf("%s ran %d times, want %d", name, got, want)
		}
	}
}

func TestPublisher_RepublishFailedEvent(t *testing.T) {
	t.Parallel()

	fake := &fakeMessagePublisher{}
	event := job.FailedEvent{EventType: "MATCH_SAVED", Payload: `{"type":"MATCH_SAVED","payload":{"match_id":7}}`}

	// Parked before the handler was recorded: it goes to every consumer.
	if err := NewPublisher(fake).RepublishFailedEvent(context.Background(), event); err != nil {
		t.Fatal(err)
	}

	if fake.topics[0] != "MATCH_SAVED" || !json.Valid(fake.payloads[0]) || string(fake.payloads[0]) != event.Payload {
		t.Errorf("published %s on %s, want the parked payload on its stream", fake.payloads[0], fake.topics[0])
	}

	if _, ok := fake.metadata[0][MetadataHandler]; ok {
		t.Errorf("metadata = %v, want no handler", fake.metadata[0])
	}
}

// runFailingRouter starts a router with three consumers of MATCHES_FETCHED, of
// which only awards succeeds.
func runFailingRouter(t *testing.T, pubsub *gochannel.GoChannel, parked parkedChan, seen *handled) *message.Router {
	t.Helper()
	router, err := message.NewRouter(message.RouterConfig{}, watermill.NopLogger{})
	if err != nil {
		t.Fatal(err)
	}

	router.AddMiddleware(TargetMiddleware, NewFailedEventMiddleware(parked, internalmetrics.NewParkedEventsCounter()).Middleware)

	for _, name := range []string{"standings", "coaches", "awards"} {
		router.AddConsumerHandler(name, string(domainevent.MatchesFetched), pubsub, func(msg *message.Message) error {
			seen.add(name, msg.Metadata.Get(MetadataRunID))

			if name != "awards" {
				return errors.New(name + " failed")
			}

			return nil
		})
	}

	go func() { _ = router.Run(t.Context()) }()

	<-router.Running()

	return router
}

func receiveParked(t *testing.T, parked parkedChan) job.FailedEvent {
	t.Helper()

	select {
	case event := <-parked:
		return event
	case <-time.After(5 * time.Second):
		t.Fatal("no event parked")

		return job.FailedEvent{}
	}
}
