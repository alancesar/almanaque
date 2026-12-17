package fifa

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

var (
	//go:embed testdata
	fixtures embed.FS
)

type (
	roundTripFunc func(*http.Request) (*http.Response, error)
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

	return NewClient(srv.URL, nil)
}

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestNewClient_Transport(t *testing.T) {
	t.Parallel()

	t.Run("nil defaults to http.DefaultTransport", func(t *testing.T) {
		t.Parallel()

		c := NewClient("https://example.test", nil)
		if c.httpClient.Transport != http.DefaultTransport {
			t.Errorf("Transport = %T, want http.DefaultTransport", c.httpClient.Transport)
		}

		if c.httpClient.Timeout != defaultTimeout {
			t.Errorf("Timeout = %v, want %v", c.httpClient.Timeout, defaultTimeout)
		}
	})

	t.Run("uses custom transport", func(t *testing.T) {
		t.Parallel()

		called := false
		transport := roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			called = true

			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(strings.NewReader(`{"Name":"x"}`)),
			}, nil
		})

		c := NewClient("https://example.test", transport)

		var out struct{ Name string }
		if err := c.doGet(t.Context(), "https://example.test/ping", &out); err != nil {
			t.Fatalf("doGet() error = %v", err)
		}

		if !called {
			t.Error("custom transport was not called")
		}

		if out.Name != "x" {
			t.Errorf("Name = %q, want %q", out.Name, "x")
		}
	})
}

func TestClient_doGet_Status(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		status     int
		wantStatus int
	}{
		{name: "not found", status: http.StatusNotFound, wantStatus: http.StatusNotFound},
		{name: "server error", status: http.StatusInternalServerError, wantStatus: http.StatusInternalServerError},
		{name: "ok", status: http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(`{"Name":"x"}`))
			}))
			t.Cleanup(srv.Close)

			var out struct{ Name string }
			err := NewClient(srv.URL, nil).doGet(t.Context(), srv.URL, &out)

			if tt.wantStatus == 0 {
				if err != nil {
					t.Fatalf("doGet() error = %v, want nil", err)
				}
				if out.Name != "x" {
					t.Errorf("Name = %q, want %q", out.Name, "x")
				}
				return
			}

			var se *StatusError
			if !errors.As(err, &se) {
				t.Fatalf("doGet() error = %v, want *StatusError", err)
			}
			if se.StatusCode != tt.wantStatus {
				t.Errorf("StatusCode = %d, want %d", se.StatusCode, tt.wantStatus)
			}
			if out.Name != "" {
				t.Errorf("output was decoded on error: %q", out.Name)
			}
		})
	}
}

func TestClient_doGet_ContextCanceled(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"Name":"x"}`))
	}))
	t.Cleanup(srv.Close)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	var out struct{ Name string }
	if err := NewClient(srv.URL, nil).doGet(ctx, srv.URL, &out); !errors.Is(err, context.Canceled) {
		t.Fatalf("doGet() error = %v, want context.Canceled", err)
	}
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
