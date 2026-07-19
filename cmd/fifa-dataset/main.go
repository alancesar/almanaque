package main

import (
	"context"
	"fifa-dataset/internal/database"
	eventadapter "fifa-dataset/internal/event"
	"fifa-dataset/internal/fifa"
	"fifa-dataset/pkg/usecase"
	"log"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill-redisstream/pkg/redisstream"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

const (
	fifaWorldCupCompetitionID = 17
	redisAddr                 = "localhost:6379"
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

	redisClient := redis.NewClient(&redis.Options{Addr: redisAddr})
	publisher, err := redisstream.NewPublisher(redisstream.PublisherConfig{Client: redisClient}, watermill.NewStdLogger(false, false))
	if err != nil {
		log.Fatal(err)
	}

	backfill := usecase.NewBackfill(client, repository, eventadapter.NewPublisher(publisher))

	if err := backfill.Execute(context.Background(), fifaWorldCupCompetitionID); err != nil {
		log.Fatal(err)
	}
}
