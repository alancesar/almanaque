package log

import (
	"context"
	"log/slog"
	"testing"
)

type (
	ctxKey struct{}

	ctxCapturingHandler struct {
		slog.Handler

		got *any
	}
)

func (h ctxCapturingHandler) Handle(ctx context.Context, _ slog.Record) error {
	*h.got = ctx.Value(ctxKey{})

	return nil
}

func (h ctxCapturingHandler) Enabled(context.Context, slog.Level) bool { return true }

func TestAdapter_InfoPassesContext(t *testing.T) {
	t.Parallel()

	var got any

	adapter := NewAdapter(slog.New(ctxCapturingHandler{got: &got}))
	adapter.Info(context.WithValue(context.Background(), ctxKey{}, "span"), "hello", map[string]any{"k": "v"})

	if got != "span" {
		t.Errorf("handler ctx value = %v, want the caller's context (it carries the trace)", got)
	}
}
