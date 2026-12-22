package admin

import (
	"context"
	"errors"
	"sync"
	"testing"

	"almanaque/internal/database"
	"almanaque/internal/testdb"
	"almanaque/pkg/apperr"
	"almanaque/pkg/job"
)

const (
	failedPayload = `{"type":"MATCHES_FETCHED"}`
)

type (
	fakeRepublisher struct {
		mu     sync.Mutex
		events []job.FailedEvent
		err    error
	}
)

func (f *fakeRepublisher) RepublishFailedEvent(_ context.Context, event job.FailedEvent) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if f.err != nil {
		return f.err
	}

	f.events = append(f.events, event)

	return nil
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestListFailedEvents(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	ctx := context.Background()
	repository := database.NewPostgres(testdb.Open(t))
	list := NewListFailedEvents(repository)

	empty, err := list.Execute(ctx)
	if err != nil || empty.Total != 0 || empty.Events == nil {
		t.Fatalf("empty list = %+v, %v, want no events and a non-nil slice", empty, err)
	}

	parkTwoFailures(t, repository)

	parked, err := list.Execute(ctx)
	if err != nil || parked.Total != 2 || len(parked.Events) != 2 {
		t.Fatalf("parked = %+v, %v, want 2", parked, err)
	}

	limited, err := repository.ListFailedEvents(ctx, 1)
	if err != nil || limited.Total != 2 || len(limited.Events) != 1 {
		t.Errorf("limited = %+v, %v, want 1 event of 2", limited, err)
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestRepublishFailedEvent_StaysParkedWhenPublishingFails(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	db := testdb.Open(t)
	repository := database.NewPostgres(db)
	parkTwoFailures(t, repository)

	broken := errors.New("redis down")

	err := NewRepublishFailedEvent(repository, &fakeRepublisher{err: broken}).Execute(context.Background(), "e1", "standings")
	if !errors.Is(err, broken) {
		t.Errorf("err = %v, want %v", err, broken)
	}

	testdb.AssertCount(t, db, "failed_event", 2)
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestRepublishFailedEvent_TwoClicksPublishItOnce(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	db := testdb.Open(t)
	repository := database.NewPostgres(db)
	parkTwoFailures(t, repository)

	republisher := &fakeRepublisher{}
	republish := NewRepublishFailedEvent(repository, republisher)
	results := make(chan error, 2)

	for range 2 {
		go func() { results <- republish.Execute(context.Background(), "e1", "standings") }()
	}

	first, second := <-results, <-results
	if first != nil {
		first, second = second, first
	}

	if first != nil || !errors.Is(second, apperr.ErrRecordNotFound) {
		t.Errorf("results = %v and %v, want one success and one ErrRecordNotFound", first, second)
	}

	if len(republisher.events) != 1 {
		t.Fatalf("published = %+v, want 1", republisher.events)
	}

	got := republisher.events[0]
	if got.Handler != "standings" || got.Payload != failedPayload || got.Metadata["run_id"] != "9" {
		t.Errorf("published = %+v, want the parked event", got)
	}

	testdb.AssertCount(t, db, "failed_event", 1)
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestDiscardFailedEvent(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	ctx := context.Background()
	db := testdb.Open(t)
	repository := database.NewPostgres(db)
	discard := NewDiscardFailedEvent(repository)

	parkTwoFailures(t, repository)

	if err := discard.Execute(ctx, "e1", "coaches"); err != nil {
		t.Fatal(err)
	}

	testdb.AssertCount(t, db, "failed_event", 1)

	if err := discard.Execute(ctx, "e1", "coaches"); !errors.Is(err, apperr.ErrRecordNotFound) {
		t.Errorf("discard again: err = %v, want ErrRecordNotFound", err)
	}
}

func TestFailedEvents_RequireAnEventID(t *testing.T) {
	t.Parallel()

	if err := NewRepublishFailedEvent(nil, nil).Execute(context.Background(), "", "standings"); !errors.Is(err, apperr.ErrInvalidInput) {
		t.Errorf("republish err = %v, want ErrInvalidInput", err)
	}

	if err := NewDiscardFailedEvent(nil).Execute(context.Background(), "", "standings"); !errors.Is(err, apperr.ErrInvalidInput) {
		t.Errorf("discard err = %v, want ErrInvalidInput", err)
	}
}

// parkTwoFailures parks event e1 failing in two handlers, one of them delivered
// twice: that is two failures, not three.
func parkTwoFailures(t *testing.T, repository *database.Postgres) {
	t.Helper()

	standings := job.FailedEvent{
		EventID: "e1", EventType: "MATCHES_FETCHED", Handler: "standings", Reason: "fifa down",
		Payload: failedPayload, Metadata: map[string]string{"run_id": "9"},
	}
	coaches := standings
	coaches.Handler = "coaches"
	coaches.Metadata = nil

	for _, event := range []job.FailedEvent{standings, coaches, standings} {
		if err := repository.SaveFailedEvent(t.Context(), event); err != nil {
			t.Fatal(err)
		}
	}
}
