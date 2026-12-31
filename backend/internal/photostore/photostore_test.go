package photostore_test

import (
	"errors"
	"io"
	"net/http"
	"os"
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

func TestDownload_Redirects(t *testing.T) {
	t.Parallel()

	const source = "https://photos.example.test/0"

	allowed := []string{"photos.example.test"}

	tests := []struct {
		name         string
		hosts        []string
		redirects    []string
		wantErr      error
		wantRequests int
	}{
		{name: "follows the allowed host", hosts: allowed, redirects: []string{"https://photos.example.test/1"}, wantRequests: 2},
		{name: "follows a relative location", hosts: allowed, redirects: []string{"/1"}, wantRequests: 2},
		{name: "refuses another host", hosts: allowed, redirects: []string{"https://other.example.test/1"}, wantErr: photostore.ErrRedirectRefused, wantRequests: 1},
		{name: "refuses a host that only starts the same", hosts: allowed, redirects: []string{"https://photos.example.test.evil.test/1"}, wantErr: photostore.ErrRedirectRefused, wantRequests: 1},
		{name: "refuses plain http", hosts: allowed, redirects: []string{"http://photos.example.test/1"}, wantErr: photostore.ErrRedirectRefused, wantRequests: 1},
		{name: "refuses user info", hosts: allowed, redirects: []string{"https://user@photos.example.test/1"}, wantErr: photostore.ErrRedirectRefused, wantRequests: 1},
		{name: "refuses another host after an allowed one", hosts: allowed, redirects: []string{"/1", "https://other.example.test/2"}, wantErr: photostore.ErrRedirectRefused, wantRequests: 2},
		{name: "follows three redirects", hosts: allowed, redirects: []string{"/1", "/2", "/3"}, wantRequests: 4},
		{name: "refuses a fourth redirect", hosts: allowed, redirects: []string{"/1", "/2", "/3", "/4"}, wantErr: photostore.ErrRedirectRefused, wantRequests: 4},
		{name: "follows any host without a list", redirects: []string{"https://other.example.test/1"}, wantRequests: 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			requests := 0
			client := photostore.NewClient(roundTripFunc(func(req *http.Request) (*http.Response, error) {
				resp := &http.Response{
					StatusCode: http.StatusOK,
					Header:     http.Header{"Content-Type": []string{"image/png"}},
					Body:       io.NopCloser(strings.NewReader("png")),
					Request:    req,
				}

				if requests < len(tt.redirects) {
					resp.StatusCode = http.StatusFound
					resp.Header.Set("Location", tt.redirects[requests])
				}

				requests++

				return resp, nil
			}))
			store := photostore.NewStore(photostore.Config{Extension: "img", RedirectHosts: tt.hosts}, t.TempDir(), client)

			if err := store.Download(t.Context(), 1, source); !errors.Is(err, tt.wantErr) {
				t.Fatalf("Download() error = %v, want %v", err, tt.wantErr)
			}

			if requests != tt.wantRequests {
				t.Errorf("requests = %d, want %d", requests, tt.wantRequests)
			}

			if got := store.Exists(1); got != (tt.wantErr == nil) {
				t.Errorf("Exists = %v, want %v", got, tt.wantErr == nil)
			}

			if client.CheckRedirect != nil {
				t.Error("Download changed the caller's client")
			}
		})
	}
}

func TestDownload_TooLarge(t *testing.T) {
	t.Parallel()

	client := photostore.NewClient(roundTripFunc(func(req *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"image/jpeg"}},
			Body:       io.NopCloser(strings.NewReader(strings.Repeat("x", 10<<20+1))),
			Request:    req,
		}, nil
	}))
	dir := t.TempDir()

	err := photostore.NewStore(photostore.Config{Extension: "img"}, dir, client).Download(t.Context(), 1, "https://photos.example.test/0")
	if !errors.Is(err, photostore.ErrTooLarge) {
		t.Errorf("Download() error = %v, want ErrTooLarge", err)
	}

	if files, _ := os.ReadDir(dir); len(files) != 0 {
		t.Errorf("a photo cut short was stored: %v", files)
	}
}
