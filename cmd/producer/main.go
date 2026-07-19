package main

import (
	"context"
	"fifa-dataset/internal/database"
	eventadapter "fifa-dataset/internal/event"
	"fifa-dataset/internal/fifa"
	internallog "fifa-dataset/internal/log"
	"fifa-dataset/pkg/usecase"

	"github.com/ThreeDotsLabs/watermill-redisstream/pkg/redisstream"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

const (
	fifaWorldCupCompetitionID = 17
	redisAddr                 = "localhost:6379"
	lokiPushURL               = "http://localhost:3100/loki/api/v1/push"
)

func main() {
	logger := internallog.New("fifa-dataset", lokiPushURL)

	db, err := gorm.Open(sqlite.Open("fifa.db"), &gorm.Config{Logger: gormlogger.Default.LogMode(gormlogger.Silent)})
	if err != nil {
		logger.Fatal().Err(err).Msg("open database")
	}

	repository, err := database.NewGorm(db)
	if err != nil {
		logger.Fatal().Err(err).Msg("create repository")
	}

	client := fifa.NewClient("https://api.fifa.com/api/v3")

	redisClient := redis.NewClient(&redis.Options{Addr: redisAddr})
	publisher, err := redisstream.NewPublisher(redisstream.PublisherConfig{Client: redisClient}, internallog.NewWatermillAdapter(logger))
	if err != nil {
		logger.Fatal().Err(err).Msg("create redis stream publisher")
	}

	backfill := usecase.NewBackfill(client, repository, eventadapter.NewPublisher(publisher), internallog.NewAdapter(logger))

	if err := backfill.Execute(context.Background(), fifaWorldCupCompetitionID); err != nil {
		logger.Fatal().Err(err).Msg("run backfill")
	}
}
