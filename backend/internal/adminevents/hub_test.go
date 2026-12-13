package adminevents_test

import (
	"context"
	"io"
	"log/slog"
	"slices"
	"sync"
	"testing"
	"time"

	"fifa-dataset/internal/adminevents"
)

type (
	fakeListener struct {
		mu     sync.Mutex
		notify func(string)
		runs   int
		ready  chan struct{}
	}
)

func newFakeListener() *fakeListener {
	return &fakeListener{ready: make(chan struct{}, 4)}
}

func (f *fakeListener) listen(ctx context.Context, notify func(string)) error {
	f.mu.Lock()
	f.notify = notify
	f.runs++
	f.mu.Unlock()

	f.ready <- struct{}{}
	<-ctx.Done()

	return ctx.Err()
}

func (f *fakeListener) send(table string) {
	f.mu.Lock()
	notify := f.notify
	f.mu.Unlock()

	notify(table)
}

func TestHub_CoalescesABurstIntoOneEventPerTopic(t *testing.T) {
	t.Parallel()

	hub, fake := startHub(t)
	sub := hub.Subscribe()
	defer sub.Close()

	for range 50 {
		fake.send("admin_job_step")
	}
	fake.send("admin_job_run")
	fake.send("stadium_photo")

	got := waitReady(t, sub)
	if want := []string{adminevents.TopicJob, adminevents.TopicPhotos}; !slices.Equal(got, want) {
		t.Errorf("topics = %v, want %v", got, want)
	}

	select {
	case <-sub.Ready():
		t.Errorf("a second event arrived for the same burst: %v", sub.Take())
	case <-time.After(500 * time.Millisecond):
	}
}

func TestHub_ResyncAnnouncesEveryTopic(t *testing.T) {
	t.Parallel()

	hub, fake := startHub(t)
	sub := hub.Subscribe()
	defer sub.Close()

	fake.send(adminevents.Resync)

	got := waitReady(t, sub)
	if want := []string{adminevents.TopicJob, adminevents.TopicPhotos}; !slices.Equal(got, want) {
		t.Errorf("topics = %v, want %v", got, want)
	}
}

func TestHub_IgnoresUnknownTablesAndClosedSubscriptions(t *testing.T) {
	t.Parallel()

	hub, fake := startHub(t)
	open := hub.Subscribe()
	defer open.Close()

	closed := hub.Subscribe()
	closed.Close()

	fake.send("season")

	select {
	case <-open.Ready():
		t.Errorf("an unknown table produced %v", open.Take())
	case <-time.After(500 * time.Millisecond):
	}

	fake.send("stadium_photo")

	if got := waitReady(t, open); !slices.Equal(got, []string{adminevents.TopicPhotos}) {
		t.Errorf("topics = %v, want [photos]", got)
	}

	select {
	case <-closed.Ready():
		t.Error("a closed subscription still received an event")
	default:
	}
}

func startHub(t *testing.T) (*adminevents.Hub, *fakeListener) {
	t.Helper()

	fake := newFakeListener()
	hub := adminevents.NewHub(fake.listen, slog.New(slog.NewTextHandler(io.Discard, nil)))

	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)

	go hub.Run(ctx)

	select {
	case <-fake.ready:
	case <-time.After(2 * time.Second):
		t.Fatal("listener never started")
	}

	return hub, fake
}

func waitReady(t *testing.T, sub *adminevents.Subscription) []string {
	t.Helper()

	select {
	case <-sub.Ready():
		topics := sub.Take()
		slices.Sort(topics)

		return topics
	case <-time.After(2 * time.Second):
		t.Fatal("no event arrived")

		return nil
	}
}
