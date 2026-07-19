package log

import "github.com/rs/zerolog"

type (
	Adapter struct {
		logger zerolog.Logger
	}
)

func NewAdapter(logger zerolog.Logger) *Adapter {
	return &Adapter{logger: logger}
}

func (a Adapter) Info(msg string, fields map[string]any) {
	event := a.logger.Info()
	for k, v := range fields {
		event = event.Interface(k, v)
	}

	event.Msg(msg)
}
