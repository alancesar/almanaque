package main

import (
	"context"
	"fifa-dataset/internal/bootstrap"
	eventadapter "fifa-dataset/internal/event"
	"fifa-dataset/internal/fifa"
	internallog "fifa-dataset/internal/log"
	"fifa-dataset/pkg/usecase"

	"github.com/ThreeDotsLabs/watermill-redisstream/pkg/redisstream"
)

const (
	fifaWorldCupCompetitionID = 17
	dbPath                    = "fifa.db"
	redisAddr                 = "localhost:6379"
	lokiPushURL               = "http://localhost:3100/loki/api/v1/push"
)

func main() {
	logger := internallog.New("fifa-dataset", lokiPushURL)

	repository, redisClient, err := bootstrap.NewDependencies(dbPath, redisAddr)
	if err != nil {
		logger.Fatal().Err(err).Msg("initialize dependencies")
	}

	client := fifa.NewClient("https://api.fifa.com/api/v3")

	publisher, err := redisstream.NewPublisher(redisstream.PublisherConfig{Client: redisClient}, internallog.NewWatermillAdapter(logger))
	if err != nil {
		logger.Fatal().Err(err).Msg("create redis stream publisher")
	}

	backfill := usecase.NewBackfill(client, repository, eventadapter.NewPublisher(publisher), internallog.NewAdapter(logger))

	if err := backfill.Execute(context.Background(), fifaWorldCupCompetitionID); err != nil {
		logger.Fatal().Err(err).Msg("run backfill")
	}
}
