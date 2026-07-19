package main

import (
	"context"
	"fifa-dataset/internal/database"
	eventadapter "fifa-dataset/internal/event"
	"fifa-dataset/internal/fifa"
	internallog "fifa-dataset/internal/log"
	"fifa-dataset/pkg/event"
	"fifa-dataset/pkg/usecase"
	stdlog "log"

	"github.com/ThreeDotsLabs/watermill-redisstream/pkg/redisstream"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

const (
	redisAddr     = "localhost:6379"
	consumerGroup = "fifa-dataset-match-details"
)

func main() {
	logger, err := internallog.New("consumer")
	if err != nil {
		stdlog.Fatal(err)
	}

	db, err := gorm.Open(sqlite.Open("fifa.db"), &gorm.Config{})
	if err != nil {
		logger.Fatal().Err(err).Msg("open database")
	}

	repository, err := database.NewGorm(db)
	if err != nil {
		logger.Fatal().Err(err).Msg("create repository")
	}

	client := fifa.NewClient("https://api.fifa.com/api/v3")
	fetchMatchDetails := usecase.NewFetchMatchDetails(client, repository)

	redisClient := redis.NewClient(&redis.Options{Addr: redisAddr})
	watermillLogger := internallog.NewWatermillAdapter(logger)

	subscriber, err := redisstream.NewSubscriber(redisstream.SubscriberConfig{
		Client:        redisClient,
		ConsumerGroup: consumerGroup,
	}, watermillLogger)
	if err != nil {
		logger.Fatal().Err(err).Msg("create redis stream subscriber")
	}

	router, err := message.NewRouter(message.RouterConfig{}, watermillLogger)
	if err != nil {
		logger.Fatal().Err(err).Msg("create watermill router")
	}

	handler := eventadapter.NewMatchSavedHandler(fetchMatchDetails)
	router.AddConsumerHandler(
		"fetch_match_details_on_match_saved",
		string(event.MatchSaved),
		subscriber,
		handler.Handle,
	)

	if err := router.Run(context.Background()); err != nil {
		logger.Fatal().Err(err).Msg("run watermill router")
	}
}
