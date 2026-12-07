package log

import (
	"context"
	"log/slog"

	"github.com/ThreeDotsLabs/watermill"
)

const (
	// levelTrace is below slog.LevelDebug, matching watermill's Trace level.
	levelTrace = slog.Level(-8)
)

type (
	// WatermillAdapter adapts a slog logger to watermill.LoggerAdapter.
	WatermillAdapter struct {
		logger *slog.Logger
	}
)

// NewWatermillAdapter returns a WatermillAdapter writing to logger.
func NewWatermillAdapter(logger *slog.Logger) *WatermillAdapter {
	return &WatermillAdapter{logger: logger}
}

// Error logs msg and err at error level.
func (a WatermillAdapter) Error(msg string, err error, fields watermill.LogFields) {
	a.logger.Error(msg, append(attrs(fields), "error", err)...)
}

// Info logs msg at info level.
func (a WatermillAdapter) Info(msg string, fields watermill.LogFields) {
	a.logger.Info(msg, attrs(fields)...)
}

// Debug logs msg at debug level.
func (a WatermillAdapter) Debug(msg string, fields watermill.LogFields) {
	a.logger.Debug(msg, attrs(fields)...)
}

// Trace logs msg below debug level.
func (a WatermillAdapter) Trace(msg string, fields watermill.LogFields) {
	a.logger.Log(context.Background(), levelTrace, msg, attrs(fields)...)
}

// With returns an adapter whose records always carry fields.
func (a WatermillAdapter) With(fields watermill.LogFields) watermill.LoggerAdapter {
	return &WatermillAdapter{logger: a.logger.With(attrs(fields)...)}
}

func attrs(fields watermill.LogFields) []any {
	args := make([]any, 0, len(fields)*2+2)
	for k, v := range fields {
		args = append(args, k, v)
	}

	return args
}
