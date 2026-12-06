package log

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"time"
)

const (
	pushTimeout = 5 * time.Second
)

type (
	// LokiWriter is an io.Writer that ships each written log line to Loki.
	LokiWriter struct {
		url    string
		labels map[string]string
		client *http.Client
	}

	lokiPushRequest struct {
		Streams []lokiStream `json:"streams"`
	}

	lokiStream struct {
		Stream map[string]string `json:"stream"`
		Values [][2]string       `json:"values"`
	}
)

// NewLokiWriter returns a writer that pushes to the Loki endpoint at url,
// tagging every stream with labels.
func NewLokiWriter(url string, labels map[string]string) *LokiWriter {
	return &LokiWriter{
		url:    url,
		labels: labels,
		client: &http.Client{Timeout: pushTimeout},
	}
}

// Write ships the raw log line to Loki synchronously, bounded by
// pushTimeout. This must not be async: fire-and-forget goroutines get
// killed when a short-lived process like the producer exits right after
// its last log line (often a Fatal), silently dropping it. Delivery is
// still best-effort — a failed push is dropped, never surfaced as a Write
// error, since losing a log line must not crash the caller.
func (w *LokiWriter) Write(p []byte) (int, error) {
	body, err := json.Marshal(lokiPushRequest{
		Streams: []lokiStream{
			{
				Stream: w.labels,
				Values: [][2]string{{strconv.FormatInt(time.Now().UnixNano(), 10), string(p)}},
			},
		},
	})
	if err != nil {
		return 0, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), pushTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, w.url, bytes.NewReader(body))
	if err != nil {
		return len(p), nil
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := w.client.Do(req)
	if err == nil {
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}

	return len(p), nil
}
