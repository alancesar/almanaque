package log

import (
	"context"
	"log/slog"
)

type (
	// Adapter adapts a slog logger to the usecase logger interface.
	Adapter struct {
		logger *slog.Logger
	}
)

// NewAdapter returns an Adapter writing to logger.
func NewAdapter(logger *slog.Logger) *Adapter {
	return &Adapter{logger: logger}
}

// Info logs msg at info level with fields as structured attributes; ctx ties
// the record to the active trace.
func (a Adapter) Info(ctx context.Context, msg string, fields map[string]any) {
	args := make([]any, 0, len(fields)*2)
	for k, v := range fields {
		args = append(args, k, v)
	}

	a.logger.InfoContext(ctx, msg, args...)
}
