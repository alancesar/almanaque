package log

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"testing"

	"github.com/ThreeDotsLabs/watermill"
)

func newWatermillAdapterTestAdapter(buf *bytes.Buffer) *WatermillAdapter {
	return NewWatermillAdapter(slog.New(slog.NewJSONHandler(buf, &slog.HandlerOptions{Level: levelTrace})))
}

func TestWatermillAdapter_Error(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	newWatermillAdapterTestAdapter(&buf).Error("boom", errors.New("bad"), watermill.LogFields{"topic": "x"})

	record := decodeLine(t, &buf)
	if record["level"] != "ERROR" || record["msg"] != "boom" || record["error"] != "bad" || record["topic"] != "x" {
		t.Errorf("unexpected record: %v", record)
	}
}

func TestWatermillAdapter_Trace(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	newWatermillAdapterTestAdapter(&buf).Trace("tick", nil)

	if got := decodeLine(t, &buf)["level"]; got != "DEBUG-4" {
		t.Errorf("level = %v, want DEBUG-4", got)
	}
}

func TestWatermillAdapter_With(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	newWatermillAdapterTestAdapter(&buf).With(watermill.LogFields{"handler": "h"}).Info("hello", nil)

	record := decodeLine(t, &buf)
	if record["handler"] != "h" || record["msg"] != "hello" {
		t.Errorf("unexpected record: %v", record)
	}
}

func decodeLine(t *testing.T, buf *bytes.Buffer) map[string]any {
	t.Helper()

	var record map[string]any
	if err := json.Unmarshal(buf.Bytes(), &record); err != nil {
		t.Fatalf("decode log line %q: %v", buf.String(), err)
	}

	return record
}
