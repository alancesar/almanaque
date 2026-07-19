package main

import (
	"context"
	"fifa-dataset/internal/database"
	eventadapter "fifa-dataset/internal/event"
	"fifa-dataset/internal/fifa"
	"fifa-dataset/pkg/usecase"
	"os"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill-redisstream/pkg/redisstream"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

const (
	fifaWorldCupCompetitionID = 17
	redisAddr                 = "localhost:6379"
)

func main() {
	logger := zerolog.New(zerolog.ConsoleWriter{Out: os.Stdout}).
		With().
		Timestamp().
		Str("service", "fifa-dataset").
		Logger()

	db, err := gorm.Open(sqlite.Open("fifa.db"), &gorm.Config{})
	if err != nil {
		logger.Fatal().Err(err).Msg("open database")
	}

	repository, err := database.NewGorm(db)
	if err != nil {
		logger.Fatal().Err(err).Msg("create repository")
	}

	client := fifa.NewClient("https://api.fifa.com/api/v3")

	redisClient := redis.NewClient(&redis.Options{Addr: redisAddr})
	publisher, err := redisstream.NewPublisher(redisstream.PublisherConfig{Client: redisClient}, NewWatermillAdapter(logger))
	if err != nil {
		logger.Fatal().Err(err).Msg("create redis stream publisher")
	}

	backfill := usecase.NewBackfill(client, repository, eventadapter.NewPublisher(publisher), NewUsecaseAdapter(logger))

	if err := backfill.Execute(context.Background(), fifaWorldCupCompetitionID); err != nil {
		logger.Fatal().Err(err).Msg("run backfill")
	}
}

type WatermillAdapter struct {
	logger zerolog.Logger
}

func NewWatermillAdapter(logger zerolog.Logger) *WatermillAdapter {
	return &WatermillAdapter{logger: logger}
}

func (a WatermillAdapter) Error(msg string, err error, fields watermill.LogFields) {
	event := a.logger.Error().Err(err)
	for k, v := range fields {
		event = event.Interface(k, v)
	}
	event.Msg(msg)
}

func (a WatermillAdapter) Info(msg string, fields watermill.LogFields) {
	event := a.logger.Info()
	for k, v := range fields {
		event = event.Interface(k, v)
	}
	event.Msg(msg)
}

func (a WatermillAdapter) Debug(msg string, fields watermill.LogFields) {
	event := a.logger.Debug()
	for k, v := range fields {
		event = event.Interface(k, v)
	}
	event.Msg(msg)
}

func (a WatermillAdapter) Trace(msg string, fields watermill.LogFields) {
	event := a.logger.Trace()
	for k, v := range fields {
		event = event.Interface(k, v)
	}
	event.Msg(msg)
}

func (a WatermillAdapter) With(fields watermill.LogFields) watermill.LoggerAdapter {
	ctx := a.logger.With()
	for k, v := range fields {
		ctx = ctx.Interface(k, v)
	}
	return &WatermillAdapter{logger: ctx.Logger()}
}

type UsecaseAdapter struct {
	logger zerolog.Logger
}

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
