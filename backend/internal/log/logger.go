package log

import (
	"log/slog"
	"os"
	"sync/atomic"
)

var (
	flush atomic.Pointer[func()]
)

// New returns a logger that writes human-readable lines to stdout and also to
// each extra handler (e.g. the OTLP one), tagging every record with the
// service name.
func New(service string, extra ...slog.Handler) *slog.Logger {
	handlers := []slog.Handler{slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})}

	for _, h := range extra {
		if h != nil {
			handlers = append(handlers, h)
		}
	}

	return slog.New(slog.NewMultiHandler(handlers...)).With("service", service)
}

// OnFatal registers fn to run before Fatal exits, so asynchronous exporters
// can flush the last records (os.Exit skips deferred calls).
func OnFatal(fn func()) {
	flush.Store(&fn)
}

// Fatal logs msg and err at error level, then exits the process with status 1.
// slog has no fatal level, so this stands in for zerolog's Fatal().
func Fatal(logger *slog.Logger, msg string, err error, args ...any) {
	logger.Error(msg, append(args, "error", err)...)

	if fn := flush.Load(); fn != nil {
		(*fn)()
	}

	os.Exit(1)
}
