package admin_test

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"almanaque/internal/handler"
	"almanaque/internal/handler/admin"
	"almanaque/pkg/football"
)

type (
	fakeBroadcastsLister struct{}

	fakeBroadcastsRequester struct {
		err error
	}

	fakeBroadcastCountries struct {
		added, removed []string
		removeErr      error
	}

	listAdapter   struct{ c *fakeBroadcastCountries }
	adderAdapter  struct{ c *fakeBroadcastCountries }
	removeAdapter struct{ c *fakeBroadcastCountries }
)

func (fakeBroadcastsLister) Execute(_ context.Context, seasonID uint) (football.SeasonBroadcasts, error) {
	return football.SeasonBroadcasts{SeasonID: seasonID, Countries: []football.BroadcastCountry{{CountryCode: "BRA", Matches: 104}}}, nil
}

func (f fakeBroadcastsRequester) Execute(_ context.Context, seasonID uint) (football.JobRun, error) {
	return football.JobRun{RunID: 8, SeasonID: seasonID}, f.err
}

func (f *fakeBroadcastCountries) List(context.Context) ([]football.BroadcastCountry, error) {
	return nil, nil
}

func (f *fakeBroadcastCountries) Add(_ context.Context, code string) error {
	if len(code) != 3 {
		return fmt.Errorf("%w: bad code", football.ErrInvalidInput)
	}

	f.added = append(f.added, code)

	return nil
}

func (f *fakeBroadcastCountries) Remove(_ context.Context, code string) error {
	f.removed = append(f.removed, code)

	return f.removeErr
}

func (a listAdapter) Execute(ctx context.Context) ([]football.BroadcastCountry, error) {
	return a.c.List(ctx)
}

func (a adderAdapter) Execute(ctx context.Context, code string) error { return a.c.Add(ctx, code) }

func (a removeAdapter) Execute(ctx context.Context, code string) error { return a.c.Remove(ctx, code) }

func TestHandler_Broadcasts(t *testing.T) {
	t.Parallel()

	newHandler := func(requester fakeBroadcastsRequester, countries *fakeBroadcastCountries) http.Handler {
		responder := handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))

		return admin.NewHandler(responder, fakeAvailableLister{}, &fakeRequester{}, fakeIngestionGetter{},
			statsUsecases(nil), photosUsecases(nil), rankingsUsecases(nil), admin.FeatureFlags{}).
			WithBroadcasts(admin.Broadcasts{
				Lister:    fakeBroadcastsLister{},
				Requester: requester,
				Countries: listAdapter{countries},
				Adder:     adderAdapter{countries},
				Remover:   removeAdapter{countries},
			}).Routes()
	}

	do := func(h http.Handler, method, target string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), method, target, nil))

		return rec
	}

	t.Run("lists the countries, an empty list as []", func(t *testing.T) {
		t.Parallel()

		rec := do(newHandler(fakeBroadcastsRequester{}, &fakeBroadcastCountries{}), http.MethodGet, "/broadcast-countries")
		if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != "[]" {
			t.Errorf("status = %d, body = %s, want 200 and []", rec.Code, rec.Body.String())
		}
	})

	t.Run("adds and removes a country", func(t *testing.T) {
		t.Parallel()

		countries := &fakeBroadcastCountries{}
		h := newHandler(fakeBroadcastsRequester{}, countries)

		if rec := do(h, http.MethodPut, "/broadcast-countries/por"); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"POR"`) {
			t.Errorf("PUT status = %d, body = %s, want 200 with POR", rec.Code, rec.Body.String())
		}

		if rec := do(h, http.MethodPut, "/broadcast-countries/BRAZIL"); rec.Code != http.StatusBadRequest {
			t.Errorf("PUT of a bad code status = %d, want 400", rec.Code)
		}

		if rec := do(h, http.MethodDelete, "/broadcast-countries/POR"); rec.Code != http.StatusNoContent {
			t.Errorf("DELETE status = %d, want 204", rec.Code)
		}

		countries.removeErr = football.ErrRecordNotFound
		if rec := do(h, http.MethodDelete, "/broadcast-countries/ARG"); rec.Code != http.StatusNotFound {
			t.Errorf("DELETE of a country not listed status = %d, want 404", rec.Code)
		}
	})

	t.Run("serves a season's broadcasts and queues a refresh", func(t *testing.T) {
		t.Parallel()

		h := newHandler(fakeBroadcastsRequester{}, &fakeBroadcastCountries{})

		if rec := do(h, http.MethodGet, "/seasons/9/broadcasts"); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"season_id":9`) {
			t.Errorf("GET status = %d, body = %s", rec.Code, rec.Body.String())
		}

		if rec := do(h, http.MethodPost, "/seasons/9/broadcasts/refresh"); rec.Code != http.StatusAccepted {
			t.Errorf("POST status = %d, want 202", rec.Code)
		}

		if rec := do(h, http.MethodPost, "/seasons/abc/broadcasts/refresh"); rec.Code != http.StatusBadRequest {
			t.Errorf("POST with a bad season status = %d, want 400", rec.Code)
		}
	})

	t.Run("a refresh already active answers 409", func(t *testing.T) {
		t.Parallel()

		h := newHandler(fakeBroadcastsRequester{err: football.ErrConflict}, &fakeBroadcastCountries{})

		if rec := do(h, http.MethodPost, "/seasons/9/broadcasts/refresh"); rec.Code != http.StatusConflict {
			t.Errorf("POST status = %d, want 409", rec.Code)
		}
	})

	t.Run("the routes are absent without the usecases", func(t *testing.T) {
		t.Parallel()

		responder := handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))
		h := admin.NewHandler(responder, fakeAvailableLister{}, &fakeRequester{}, fakeIngestionGetter{},
			statsUsecases(nil), photosUsecases(nil), rankingsUsecases(nil), admin.FeatureFlags{}).Routes()

		if rec := do(h, http.MethodGet, "/broadcast-countries"); rec.Code != http.StatusNotFound {
			t.Errorf("status = %d, want 404", rec.Code)
		}
	})
}
