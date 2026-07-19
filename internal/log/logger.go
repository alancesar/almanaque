package log

import (
	"io"
	"os"
	"path/filepath"

	"github.com/rs/zerolog"
)

const (
	dirName  = "logs"
	dirPerm  = 0o755
	filePerm = 0o644
)

func New(service string) (zerolog.Logger, error) {
	if err := os.MkdirAll(dirName, dirPerm); err != nil {
		return zerolog.Logger{}, err
	}

	file, err := os.OpenFile(
		filepath.Join(dirName, service+".log"),
		os.O_APPEND|os.O_CREATE|os.O_WRONLY,
		filePerm,
	)
	if err != nil {
		return zerolog.Logger{}, err
	}

	writer := io.MultiWriter(zerolog.ConsoleWriter{Out: os.Stdout}, file)

	return zerolog.New(writer).
		With().
		Timestamp().
		Str("service", service).
		Logger(), nil
}
