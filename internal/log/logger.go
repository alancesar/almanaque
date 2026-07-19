package log

import (
	"io"
	"os"

	"github.com/rs/zerolog"
)

const lokiPushURL = "http://localhost:3100/loki/api/v1/push"

func New(service string) zerolog.Logger {
	writer := io.MultiWriter(
		zerolog.ConsoleWriter{Out: os.Stdout},
		NewLokiWriter(lokiPushURL, map[string]string{"job": "fifa-dataset", "service": service}),
	)

	return zerolog.New(writer).
		With().
		Timestamp().
		Str("service", service).
		Logger()
}
