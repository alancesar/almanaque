package stadiumphoto_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"fifa-dataset/internal/stadiumphoto"
)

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
			wantErr: stadiumphoto.ErrNotImage,
		},
		{
			name:    "reports a rate limit",
			handler: func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTooManyRequests) },
			wantErr: stadiumphoto.ErrRateLimited,
		},
		{
			name:    "reports another status",
			handler: func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNotFound) },
			wantErr: stadiumphoto.ErrUnexpectedStatus,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(tt.handler)
			defer server.Close()

			dir := t.TempDir()

			err := stadiumphoto.Download(t.Context(), server.Client(), dir, 9, server.URL)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}

			if got := stadiumphoto.Exists(dir, 9); got != (tt.wantErr == nil) {
				t.Errorf("Exists = %v, want %v", got, tt.wantErr == nil)
			}

			entries, _ := os.ReadDir(dir)
			if tt.wantErr != nil && len(entries) != 0 {
				t.Errorf("dir holds %d files after a failure, want none", len(entries))
			}
		})
	}
}
