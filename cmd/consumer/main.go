package main

import (
	"context"
	"fifa-dataset/internal/database"
	eventadapter "fifa-dataset/internal/event"
	"fifa-dataset/internal/fifa"
	"fifa-dataset/pkg/event"
	"fifa-dataset/pkg/usecase"
	"log"

	"github.com/ThreeDotsLabs/watermill"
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
	db, err := gorm.Open(sqlite.Open("fifa.db"), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

	repository, err := database.NewGorm(db)
	if err != nil {
		log.Fatal(err)
	}

	client := fifa.NewClient("https://api.fifa.com/api/v3")
	fetchMatchDetails := usecase.NewFetchMatchDetails(client, repository)

	redisClient := redis.NewClient(&redis.Options{Addr: redisAddr})
	logger := watermill.NewStdLogger(false, false)

	subscriber, err := redisstream.NewSubscriber(redisstream.SubscriberConfig{
		Client:        redisClient,
		ConsumerGroup: consumerGroup,
	}, logger)
	if err != nil {
		log.Fatal(err)
	}

	router, err := message.NewRouter(message.RouterConfig{}, logger)
	if err != nil {
		log.Fatal(err)
	}

	handler := eventadapter.NewMatchSavedHandler(fetchMatchDetails)
	router.AddConsumerHandler(
		"fetch_match_details_on_match_saved",
		string(event.MatchSaved),
		subscriber,
		handler.Handle,
	)

	if err := router.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
