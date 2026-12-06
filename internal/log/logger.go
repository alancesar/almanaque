package log

import (
	"log/slog"
	"os"
)

// New returns a logger that writes human-readable lines to stdout and ships
// JSON lines to Loki, tagging every record with the service name.
func New(service, lokiPushURL string) *slog.Logger {
	handler := slog.NewMultiHandler(
		slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
		slog.NewJSONHandler(
			NewLokiWriter(lokiPushURL, map[string]string{"job": "fifa-dataset", "service": service}),
			&slog.HandlerOptions{Level: slog.LevelDebug},
		),
	)

	return slog.New(handler).With("service", service)
}

// Fatal logs msg and err at error level, then exits the process with status 1.
// slog has no fatal level, so this stands in for zerolog's Fatal().
func Fatal(logger *slog.Logger, msg string, err error, args ...any) {
	logger.Error(msg, append(args, "error", err)...)
	os.Exit(1)
}
