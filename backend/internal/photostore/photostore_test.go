package photostore_test

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"almanaque/internal/photostore"
)

type (
	roundTripFunc func(*http.Request) (*http.Response, error)
)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestNewClient_DefaultTransport(t *testing.T) {
	t.Parallel()

	client := photostore.NewClient(nil)
	if client.Transport != http.DefaultTransport {
		t.Errorf("Transport = %T, want http.DefaultTransport", client.Transport)
	}

	if client.Timeout <= 0 {
		t.Errorf("Timeout = %v, want > 0", client.Timeout)
	}
}

func TestNewClient_CustomTransport(t *testing.T) {
	t.Parallel()

	called := false
	transport := roundTripFunc(func(_ *http.Request) (*http.Response, error) {
		called = true

		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"image/png"}},
			Body:       io.NopCloser(strings.NewReader("png")),
		}, nil
	})

	client := photostore.NewClient(transport)

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://example.test/photo.png", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Do() error = %v", err)
	}

	_ = resp.Body.Close()

	if !called {
		t.Error("custom transport was not called")
	}
}
