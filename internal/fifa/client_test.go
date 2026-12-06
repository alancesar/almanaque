package fifa

import (
	"embed"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

var (
	//go:embed testdata
	fixtures embed.FS
)

// Serves the fixture, and asserts the client built the URL we expect.
func newClientTestClient(t *testing.T, wantURI, fixture string) *Client {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.RequestURI(); got != wantURI {
			t.Errorf("request URI = %q, want %q", got, wantURI)
			http.NotFound(w, r)
			return
		}

		body, err := fixtures.ReadFile("testdata/" + fixture)
		if err != nil {
			t.Errorf("read fixture: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)

	return NewClient(srv.URL)
}

// reflect.DeepEqual, but failures render through JSON so pointer fields
// (Stadium.Turf, City.Location) print as values instead of addresses.
func assertEqual[T any](t *testing.T, got, want T) {
	t.Helper()
	if reflect.DeepEqual(got, want) {
		return
	}
	t.Errorf("mismatch\n got: %s\nwant: %s", toJSON(got), toJSON(want))
}

func toJSON(v any) string {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Sprintf("%+v", v)
	}
	return string(b)
}
