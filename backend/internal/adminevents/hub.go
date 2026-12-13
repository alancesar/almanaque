// Package adminevents turns the database's admin_changes notifications into
// events the admin's streams can follow: the worker writes the progress of its
// jobs to Postgres and a trigger announces each change.
package adminevents

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

const (
	// TopicJob is a change to a job run or one of its steps.
	TopicJob = "job"
	// TopicPhotos is a change to the state of a stadium photo.
	TopicPhotos = "photos"

	// Resync is what a Listener reports when it (re)connects: the notifications
	// sent while it was away are lost, so every topic is announced.
	Resync = "*"

	coalesceWindow = 300 * time.Millisecond
	retryDelay     = 2 * time.Second
)

type (
	// Listener blocks while it listens to the database, calling notify with the
	// table name of each change (and Resync after it connects), and returns when
	// the connection fails or ctx ends.
	Listener func(ctx context.Context, notify func(table string)) error

	// Hub fans the database's notifications out to the subscribed streams. A
	// burst of changes (an ingestion writes hundreds of steps) is announced once
	// per topic per coalescing window.
	Hub struct {
		listen Listener
		logger *slog.Logger
		window time.Duration

		mu      sync.Mutex
		subs    map[*Subscription]struct{}
		pending map[string]struct{}
		timer   *time.Timer
	}

	// Subscription is one stream's view of the hub: the topics that changed
	// since it last took them. Nothing is dropped, a topic is just reported once.
	Subscription struct {
		hub     *Hub
		ready   chan struct{}
		mu      sync.Mutex
		changed map[string]struct{}
	}
)

// NewHub returns a Hub fed by listen.
func NewHub(listen Listener, logger *slog.Logger) *Hub {
	return &Hub{
		listen:  listen,
		logger:  logger,
		window:  coalesceWindow,
		subs:    make(map[*Subscription]struct{}),
		pending: make(map[string]struct{}),
	}
}

// Run listens until ctx ends, reconnecting when the connection fails.
func (h *Hub) Run(ctx context.Context) {
	for {
		err := h.listen(ctx, h.notify)
		if ctx.Err() != nil {
			return
		}

		h.logger.WarnContext(ctx, "admin events listener stopped, retrying", "error", err)

		select {
		case <-ctx.Done():
			return
		case <-time.After(retryDelay):
		}
	}
}

// Subscribe registers a stream; it must be closed when the stream ends.
func (h *Hub) Subscribe() *Subscription {
	s := &Subscription{hub: h, ready: make(chan struct{}, 1), changed: make(map[string]struct{})}

	h.mu.Lock()
	h.subs[s] = struct{}{}
	h.mu.Unlock()

	return s
}

// Ready signals that Take has topics to return.
func (s *Subscription) Ready() <-chan struct{} {
	return s.ready
}

// Take returns the topics that changed since the last call.
func (s *Subscription) Take() []string {
	s.mu.Lock()
	defer s.mu.Unlock()

	topics := make([]string, 0, len(s.changed))
	for topic := range s.changed {
		topics = append(topics, topic)
	}

	clear(s.changed)

	return topics
}

// Close unregisters the stream.
func (s *Subscription) Close() {
	s.hub.mu.Lock()
	delete(s.hub.subs, s)
	s.hub.mu.Unlock()
}

func (h *Hub) notify(table string) {
	topics := topicsOf(table)
	if len(topics) == 0 {
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	for _, topic := range topics {
		h.pending[topic] = struct{}{}
	}

	if h.timer == nil {
		h.timer = time.AfterFunc(h.window, h.flush)
	}
}

func (h *Hub) flush() {
	h.mu.Lock()
	defer h.mu.Unlock()

	for s := range h.subs {
		s.mu.Lock()
		for topic := range h.pending {
			s.changed[topic] = struct{}{}
		}
		s.mu.Unlock()

		select {
		case s.ready <- struct{}{}:
		default:
		}
	}

	clear(h.pending)
	h.timer = nil
}

func topicsOf(table string) []string {
	switch table {
	case "admin_job_run", "admin_job_step":
		return []string{TopicJob}
	case "stadium_photo":
		return []string{TopicPhotos}
	case Resync:
		return []string{TopicJob, TopicPhotos}
	default:
		return nil
	}
}
