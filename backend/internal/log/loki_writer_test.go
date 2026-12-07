package log

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

func TestLokiWriter_Write(t *testing.T) {
	t.Parallel()

	var got lokiPushRequest

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Errorf("decode request body: %v", err)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(srv.Close)

	writer := NewLokiWriter(srv.URL, map[string]string{"job": "fifa-dataset", "service": "test"})

	line := `{"level":"info","message":"hello"}`
	before := time.Now().UnixNano()
	n, err := writer.Write([]byte(line))
	after := time.Now().UnixNano()

	if err != nil {
		t.Fatalf("Write() error = %v, want nil", err)
	}
	if n != len(line) {
		t.Errorf("Write() n = %d, want %d", n, len(line))
	}

	if len(got.Streams) != 1 {
		t.Fatalf("streams = %d, want 1", len(got.Streams))
	}

	stream := got.Streams[0]
	wantLabels := map[string]string{"job": "fifa-dataset", "service": "test"}
	if stream.Stream["job"] != wantLabels["job"] || stream.Stream["service"] != wantLabels["service"] {
		t.Errorf("stream labels = %v, want %v", stream.Stream, wantLabels)
	}

	if len(stream.Values) != 1 {
		t.Fatalf("values = %d, want 1", len(stream.Values))
	}
	if stream.Values[0][1] != line {
		t.Errorf("log line = %q, want %q", stream.Values[0][1], line)
	}

	ts, err := strconv.ParseInt(stream.Values[0][0], 10, 64)
	if err != nil {
		t.Fatalf("parse timestamp: %v", err)
	}
	if ts < before || ts > after {
		t.Errorf("timestamp = %d, want between %d and %d", ts, before, after)
	}
}

func TestLokiWriter_Write_NonOKResponse(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)

	writer := NewLokiWriter(srv.URL, map[string]string{"job": "fifa-dataset"})

	line := "log line"
	n, err := writer.Write([]byte(line))
	if err != nil {
		t.Fatalf("Write() error = %v, want nil (best-effort delivery)", err)
	}
	if n != len(line) {
		t.Errorf("Write() n = %d, want %d", n, len(line))
	}
}
