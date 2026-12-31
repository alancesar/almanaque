package playerphoto_test

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"almanaque/internal/playerphoto"
	"almanaque/pkg/apperr"
)

type (
	roundTripFunc func(*http.Request) (*http.Response, error)
)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestDownload(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		handler http.HandlerFunc
		wantErr error
	}{
		{
			name: "stores an image",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "image/jpeg")
				_, _ = w.Write([]byte("jpeg bytes"))
			},
		},
		{
			name: "rejects a page",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "text/html")
				_, _ = w.Write([]byte("<html>"))
			},
			wantErr: playerphoto.ErrNotImage,
		},
		{
			name:    "reports a rate limit",
			handler: func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTooManyRequests) },
			wantErr: apperr.ErrRateLimited,
		},
		{
			name:    "reports another status",
			handler: func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNotFound) },
			wantErr: playerphoto.ErrUnexpectedStatus,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(tt.handler)
			defer server.Close()

			dir := t.TempDir()

			err := playerphoto.Download(t.Context(), server.Client(), dir, 370456, server.URL)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}

			if got := playerphoto.Exists(dir, 370456); got != (tt.wantErr == nil) {
				t.Errorf("Exists = %v, want %v", got, tt.wantErr == nil)
			}

			entries, _ := os.ReadDir(dir)
			if tt.wantErr != nil && len(entries) != 0 {
				t.Errorf("dir holds %d files after a failure, want none", len(entries))
			}
		})
	}
}

func TestStore(t *testing.T) {
	t.Parallel()

	var gotAgent string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAgent = r.Header.Get("User-Agent")

		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write([]byte("png bytes"))
	}))
	defer server.Close()

	dir := t.TempDir()
	store := playerphoto.NewStore(dir, server.Client())

	if store.Exists(8) {
		t.Fatal("Exists before download = true, want false")
	}

	if err := store.Download(t.Context(), 8, server.URL); err != nil {
		t.Fatalf("Download: %v", err)
	}

	if !store.Exists(8) {
		t.Error("Exists after download = false, want true")
	}

	if want := filepath.Join(dir, "8.img"); store.Path(8) != want || playerphoto.Path(dir, 8) != want {
		t.Errorf("Path = %q and %q, want %q", store.Path(8), playerphoto.Path(dir, 8), want)
	}

	if gotAgent != "almanaque-player-images/1.0" {
		t.Errorf("User-Agent = %q, want the player one", gotAgent)
	}

	body, err := os.ReadFile(store.Path(8))
	if err != nil || string(body) != "png bytes" {
		t.Errorf("stored file = %q, %v", body, err)
	}
}

func TestStore_DoesNotFollowARedirectToAnotherHost(t *testing.T) {
	t.Parallel()

	var otherHits atomic.Int32

	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		otherHits.Add(1)

		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write([]byte("png bytes"))
	}))
	defer other.Close()

	source := httptest.NewServer(http.RedirectHandler(other.URL, http.StatusFound))
	defer source.Close()

	store := playerphoto.NewStore(t.TempDir(), playerphoto.NewClient(nil))

	if err := store.Download(t.Context(), 8, source.URL); !errors.Is(err, playerphoto.ErrRedirectRefused) {
		t.Errorf("Download = %v, want ErrRedirectRefused", err)
	}

	if got := otherHits.Load(); got != 0 {
		t.Errorf("requests to the other host = %d, want 0", got)
	}

	if store.Exists(8) {
		t.Error("Exists after a refused redirect = true, want false")
	}
}

func TestStore_FollowsRedirectsOnlyOnTheFIFAPhotoHost(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		location string
		wantErr  error
	}{
		{name: "same host", location: "https://digitalhub.fifa.com/b"},
		{name: "another https host", location: "https://other.example.test/b", wantErr: playerphoto.ErrRedirectRefused},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			client := playerphoto.NewClient(roundTripFunc(func(req *http.Request) (*http.Response, error) {
				resp := &http.Response{
					StatusCode: http.StatusOK,
					Header:     http.Header{"Content-Type": []string{"image/png"}},
					Body:       io.NopCloser(strings.NewReader("png")),
					Request:    req,
				}

				if req.URL.Path == "/a" {
					resp.StatusCode = http.StatusFound
					resp.Header.Set("Location", tt.location)
				}

				return resp, nil
			}))
			store := playerphoto.NewStore(t.TempDir(), client)

			if err := store.Download(t.Context(), 8, "https://digitalhub.fifa.com/a"); !errors.Is(err, tt.wantErr) {
				t.Errorf("Download() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestStore_UsesItsOwnDirectory(t *testing.T) {
	t.Parallel()

	if playerphoto.DefaultDir == "data/stadiums" {
		t.Fatal("players and stadiums must not share a default directory")
	}
}

func TestNewClient_ForwardsTransport(t *testing.T) {
	t.Parallel()

	if got := playerphoto.NewClient(nil).Transport; got != http.DefaultTransport {
		t.Errorf("NewClient(nil).Transport = %T, want http.DefaultTransport", got)
	}

	custom := &http.Transport{}
	if got := playerphoto.NewClient(custom).Transport; got != custom {
		t.Errorf("NewClient(custom).Transport = %T, want custom transport", got)
	}
}

func TestCommonsStore(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	answers := []*http.Response{
		{StatusCode: http.StatusTooManyRequests, Header: http.Header{"Retry-After": {"600"}}, Body: http.NoBody},
		{StatusCode: http.StatusFound, Header: http.Header{"Location": {"https://evil.test/a.jpg"}}, Body: http.NoBody},
		{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"image/jpeg"}}, Body: io.NopCloser(strings.NewReader("jpg"))},
	}
	store := playerphoto.NewCommonsStore(dir, playerphoto.NewClient(roundTripFunc(func(req *http.Request) (*http.Response, error) {
		answer := answers[0]
		answers = answers[1:]
		answer.Request = req

		return answer, nil
	})))

	download := func() error { return store.Download(t.Context(), 7, "https://upload.wikimedia.org/a.jpg") }

	var limit apperr.RateLimitError
	if err := download(); !errors.Is(err, apperr.ErrRateLimited) || !errors.As(err, &limit) || limit.RetryAfter != 10*time.Minute {
		t.Errorf("err = %v, want rate limited for ten minutes", err)
	}

	if err := download(); !errors.Is(err, playerphoto.ErrRedirectRefused) {
		t.Errorf("err = %v, want the redirect refused", err)
	}

	if err := download(); err != nil || !store.Exists(7) || !playerphoto.CommonsExists(dir, 7) || store.HasFIFA(7) {
		t.Errorf("err = %v, exists = %v, FIFA = %v, want only the Commons photo stored", err, store.Exists(7), store.HasFIFA(7))
	}

	if err := os.WriteFile(playerphoto.Path(dir, 7), []byte("fifa"), 0o600); err != nil || !store.HasFIFA(7) {
		t.Errorf("err = %v, want FIFA's photo known", err)
	}
}
