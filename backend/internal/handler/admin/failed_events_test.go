package admin_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"almanaque/internal/handler"
	"almanaque/internal/handler/admin"
	"almanaque/pkg/apperr"
	"almanaque/pkg/job"
)

type (
	fakeFailedEventsLister struct{}

	fakeFailedEventAction struct {
		err error
		got [2]string
	}
)

func (fakeFailedEventsLister) Execute(context.Context) (job.FailedEvents, error) {
	return job.FailedEvents{Total: 1, Events: []job.FailedEvent{{
		EventID: "e1", Handler: "standings", Metadata: map[string]string{"traceparent": "x"},
	}}}, nil
}

func (f *fakeFailedEventAction) Execute(_ context.Context, eventID, name string) error {
	f.got = [2]string{eventID, name}

	return f.err
}

func TestHandler_FailedEvents(t *testing.T) {
	t.Parallel()

	do := func(republisher, discarder *fakeFailedEventAction, method, target string) *httptest.ResponseRecorder {
		responder := handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))
		h := admin.NewHandler(responder, fakeAvailableLister{}, &fakeRequester{}, fakeIngestionGetter{},
			statsUsecases(nil), photosUsecases(nil), rankingsUsecases(nil), admin.FeatureFlags{}).
			WithFailedEvents(admin.FailedEvents{Lister: fakeFailedEventsLister{}, Republisher: republisher, Discarder: discarder}).Routes()

		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), method, target, nil))

		return rec
	}

	t.Run("lists the parked events without their metadata", func(t *testing.T) {
		t.Parallel()

		rec := do(nil, nil, http.MethodGet, "/failed-events")
		body := rec.Body.String()

		if rec.Code != http.StatusOK || !strings.Contains(body, `"total":1`) || !strings.Contains(body, `"handler":"standings"`) {
			t.Errorf("status = %d, body = %s, want 200 with the event", rec.Code, body)
		}

		if strings.Contains(body, "traceparent") {
			t.Errorf("body = %s, want no metadata", body)
		}
	})

	t.Run("republishes and discards the event of the handler", func(t *testing.T) {
		t.Parallel()

		republisher, discarder := &fakeFailedEventAction{}, &fakeFailedEventAction{}
		want := [2]string{"e1", "standings"}

		if rec := do(republisher, discarder, http.MethodPost, "/failed-events/e1/republish?handler=standings"); rec.Code != http.StatusAccepted || republisher.got != want {
			t.Errorf("republish status = %d, got %v, want 202 and %v", rec.Code, republisher.got, want)
		}

		if rec := do(republisher, discarder, http.MethodDelete, "/failed-events/e1?handler=standings"); rec.Code != http.StatusNoContent || discarder.got != want {
			t.Errorf("discard status = %d, got %v, want 204 and %v", rec.Code, discarder.got, want)
		}
	})

	t.Run("answers 404 for an event that is not parked", func(t *testing.T) {
		t.Parallel()

		missing := &fakeFailedEventAction{err: apperr.ErrRecordNotFound}

		if rec := do(missing, missing, http.MethodPost, "/failed-events/e1/republish"); rec.Code != http.StatusNotFound {
			t.Errorf("republish status = %d, want 404", rec.Code)
		}

		if rec := do(missing, missing, http.MethodDelete, "/failed-events/e1"); rec.Code != http.StatusNotFound {
			t.Errorf("discard status = %d, want 404", rec.Code)
		}
	})
}
