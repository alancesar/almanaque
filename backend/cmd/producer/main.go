package main

import (
	"context"
	"time"

	"fifa-dataset/internal/bootstrap"
	"fifa-dataset/internal/cache"
	eventadapter "fifa-dataset/internal/event"
	"fifa-dataset/internal/fifa"
	internallog "fifa-dataset/internal/log"
	"fifa-dataset/pkg/usecase"

	"github.com/ThreeDotsLabs/watermill-redisstream/pkg/redisstream"
)

const (
	fifaWorldCupCompetitionID = 17
	postgresDSN               = "host=localhost user=fifa password=fifa dbname=fifa port=5432 sslmode=disable"
	redisAddr                 = "localhost:6379"
	lokiPushURL               = "http://localhost:3100/loki/api/v1/push"

	// cacheTTL keeps Redis ingestion cache entries alive for a full backfill
	// run and its retries without holding stale data indefinitely.
	cacheTTL = 30 * time.Minute

	// streamMaxLen caps every stream via approximate XADD MAXLEN trimming so
	// always-publish re-runs don't grow Redis unboundedly.
	streamMaxLen = 100_000
)

func main() {
	logger := internallog.New("fifa-dataset", lokiPushURL)

	repository, redisClient, err := bootstrap.NewDependencies(postgresDSN, redisAddr)
	if err != nil {
		internallog.Fatal(logger, "initialize dependencies", err)
	}

	cacheStore := cache.NewRedisStore(redisClient)
	cachedRepo := cache.NewCachedRepository(repository, cacheStore, cacheTTL)
	client := cache.NewCachedClient(fifa.NewClient("https://api.fifa.com/api/v3"), cacheStore, cacheTTL)

	publisher, err := redisstream.NewPublisher(redisstream.PublisherConfig{
		Client:        redisClient,
		DefaultMaxlen: streamMaxLen,
	}, internallog.NewWatermillAdapter(logger))
	if err != nil {
		internallog.Fatal(logger, "create redis stream publisher", err)
	}

	backfill := usecase.NewBackfill(client, cachedRepo, eventadapter.NewPublisher(publisher), internallog.NewAdapter(logger))

	if err := backfill.Execute(context.Background(), fifaWorldCupCompetitionID); err != nil {
		internallog.Fatal(logger, "run backfill", err)
	}
}
