package stadium_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"almanaque/internal/handler"
	"almanaque/internal/handler/stadium"
	"almanaque/internal/stadiumphoto"
	"almanaque/pkg/football"
)

type (
	fakeGetter struct {
		stadiumID uint
	}

	fakePhotoChecker struct{}
)

func (f *fakeGetter) Execute(_ context.Context, stadiumID uint) (football.StadiumDetails, error) {
	f.stadiumID = stadiumID
	return football.StadiumDetails{}, nil
}

// Execute knows a photo of every stadium but 9.
func (fakePhotoChecker) Execute(_ context.Context, stadiumID uint) (bool, error) {
	return stadiumID != 9, nil
}

func TestHandler_Get(t *testing.T) {
	t.Parallel()

	h, getter := newHandler(t, t.TempDir())

	tests := []struct {
		target string
		status int
	}{
		{"/400090323", http.StatusOK},
		{"/abc", http.StatusBadRequest},
	}

	for _, tt := range tests {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, tt.target, nil))

		if rec.Code != tt.status {
			t.Errorf("%s status = %d, want %d", tt.target, rec.Code, tt.status)
		}
	}

	if getter.stadiumID != 400090323 {
		t.Errorf("usecase stadiumID = %d, want 400090323", getter.stadiumID)
	}
}

func TestHandler_Photo(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	for _, stadiumID := range []uint{7, 9} {
		if err := os.WriteFile(stadiumphoto.Path(dir, stadiumID), []byte("\x89PNG\r\n\x1a\nbody"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	h, _ := newHandler(t, dir)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/7/photo", nil))

	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Content-Type"), "image/png") {
		t.Errorf("status = %d, content type = %q, want 200 image/png", rec.Code, rec.Header().Get("Content-Type"))
	}

	if got := rec.Header().Get("Cache-Control"); got != "public, no-cache" {
		t.Errorf("Cache-Control = %q, want the browser to ask for a new photo", got)
	}

	// The file at 9 is of a photo the stadium no longer has.
	for target, status := range map[string]int{"/8/photo": http.StatusNotFound, "/9/photo": http.StatusNotFound, "/abc/photo": http.StatusBadRequest} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, nil))

		if rec.Code != status {
			t.Errorf("%s status = %d, want %d", target, rec.Code, status)
		}
	}
}

func newHandler(t *testing.T, dir string) (http.Handler, *fakeGetter) {
	t.Helper()

	getter := &fakeGetter{}
	responder := handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))

	return stadium.NewHandler(responder, getter, fakePhotoChecker{}, dir).Routes(), getter
}
