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
	fakeReviewsLister struct {
		reviews []football.SubstitutionReview
	}

	fakeReviewResolver struct {
		err error
		got [4]uint
	}
)

func (f fakeReviewsLister) Execute(context.Context) ([]football.SubstitutionReview, error) {
	return f.reviews, nil
}

func (f *fakeReviewResolver) Execute(_ context.Context, matchID, teamID, sequence, playerID uint) error {
	f.got = [4]uint{matchID, teamID, sequence, playerID}

	return f.err
}

func TestHandler_SubstitutionReviews(t *testing.T) {
	t.Parallel()

	newHandler := func(lister fakeReviewsLister, resolver *fakeReviewResolver) http.Handler {
		responder := handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))

		return admin.NewHandler(responder, fakeAvailableLister{}, &fakeRequester{}, fakeIngestionGetter{},
			statsUsecases(nil), photosUsecases(nil), rankingsUsecases(nil), admin.FeatureFlags{}).
			WithSubstitutionReviews(admin.SubstitutionReviews{Lister: lister, Resolver: resolver}).Routes()
	}

	do := func(h http.Handler, method, target, body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), method, target, strings.NewReader(body)))

		return rec
	}

	t.Run("lists the reviews, none as []", func(t *testing.T) {
		t.Parallel()

		rec := do(newHandler(fakeReviewsLister{}, &fakeReviewResolver{}), http.MethodGet, "/substitution-reviews", "")
		if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != "[]" {
			t.Errorf("status = %d, body = %s, want 200 and []", rec.Code, rec.Body.String())
		}

		lister := fakeReviewsLister{reviews: []football.SubstitutionReview{{MatchID: 103, TeamID: 43849, Sequence: 0}}}

		rec = do(newHandler(lister, &fakeReviewResolver{}), http.MethodGet, "/substitution-reviews", "")
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"match_id":103`) {
			t.Errorf("status = %d, body = %s, want 200 with the review", rec.Code, rec.Body.String())
		}
	})

	t.Run("resolves a review with the player in the body", func(t *testing.T) {
		t.Parallel()

		resolver := &fakeReviewResolver{}

		rec := do(newHandler(fakeReviewsLister{}, resolver), http.MethodPut, "/substitution-reviews/103/43849/0", `{"player_id": 79318}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body = %s, want 200", rec.Code, rec.Body.String())
		}

		if want := [4]uint{103, 43849, 0, 79318}; resolver.got != want {
			t.Errorf("resolver got %v, want %v", resolver.got, want)
		}
	})

	t.Run("answers 400 for a bad body and for an invalid player", func(t *testing.T) {
		t.Parallel()

		resolver := &fakeReviewResolver{err: fmt.Errorf("%w: not a candidate", football.ErrInvalidInput)}
		h := newHandler(fakeReviewsLister{}, resolver)

		for _, body := range []string{``, `{}`, `{"player_id": 0}`, `{"player_id": "x"}`} {
			if rec := do(h, http.MethodPut, "/substitution-reviews/103/43849/0", body); rec.Code != http.StatusBadRequest {
				t.Errorf("body %q status = %d, want 400", body, rec.Code)
			}
		}

		if rec := do(h, http.MethodPut, "/substitution-reviews/103/43849/0", `{"player_id": 7}`); rec.Code != http.StatusBadRequest {
			t.Errorf("invalid player status = %d, want 400", rec.Code)
		}
	})

	t.Run("answers 404 for a review that does not exist", func(t *testing.T) {
		t.Parallel()

		h := newHandler(fakeReviewsLister{}, &fakeReviewResolver{err: football.ErrRecordNotFound})

		if rec := do(h, http.MethodPut, "/substitution-reviews/1/2/3", `{"player_id": 7}`); rec.Code != http.StatusNotFound {
			t.Errorf("status = %d, want 404", rec.Code)
		}
	})
}
