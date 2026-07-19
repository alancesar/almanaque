package log

import "github.com/rs/zerolog"

type (
	UsecaseAdapter struct {
		logger zerolog.Logger
	}
)

func NewUsecaseAdapter(logger zerolog.Logger) *UsecaseAdapter {
	return &UsecaseAdapter{logger: logger}
}

func (a UsecaseAdapter) Info(msg string, fields map[string]any) {
	event := a.logger.Info()
	for k, v := range fields {
		event = event.Interface(k, v)
	}

	event.Msg(msg)
}
