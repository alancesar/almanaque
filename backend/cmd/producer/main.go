package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"fifa-dataset/internal/bootstrap"
	"fifa-dataset/internal/cache"
	eventadapter "fifa-dataset/internal/event"
	"fifa-dataset/internal/fifa"
	internallog "fifa-dataset/internal/log"
	internalmetrics "fifa-dataset/internal/metrics"
	"fifa-dataset/pkg/event"
	"fifa-dataset/pkg/usecase"

	"github.com/ThreeDotsLabs/watermill-redisstream/pkg/redisstream"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/ThreeDotsLabs/watermill/message/router/middleware"
)

const (
	defaultPostgresDSN = "host=localhost user=fifa password=fifa dbname=fifa port=5432 sslmode=disable"
	defaultRedisAddr   = "localhost:6379"
	defaultLokiPushURL = "http://localhost:3100/loki/api/v1/push"
	defaultFIFAAPIURL  = "https://api.fifa.com/api/v3"

	consumerGroup = "fifa-dataset-producer"

	// cacheTTL keeps Redis ingestion cache entries alive for a full backfill
	// run and its retries without holding stale data indefinitely.
	cacheTTL = 30 * time.Minute

	// streamMaxLen caps every stream via approximate XADD MAXLEN trimming so
	// always-publish re-runs don't grow Redis unboundedly.
	streamMaxLen = 100_000

	retryMaxRetries      = 3
	retryInitialInterval = 2 * time.Second
	retryMaxInterval     = 30 * time.Second
	retryMultiplier      = 2
)

func main() {
	postgresDSN := envOrDefault("POSTGRES_DSN", defaultPostgresDSN)
	redisAddr := envOrDefault("REDIS_ADDR", defaultRedisAddr)
	lokiPushURL := envOrDefault("LOKI_PUSH_URL", defaultLokiPushURL)
	fifaAPIURL := envOrDefault("FIFA_API_URL", defaultFIFAAPIURL)

	logger := internallog.New("producer", lokiPushURL)

	repository, redisClient, err := bootstrap.NewDependencies(postgresDSN, redisAddr)
	if err != nil {
		internallog.Fatal(logger, "initialize dependencies", err)
	}

	defer func() {
		_ = redisClient.Close()
	}()

	cacheStore := cache.NewRedisStore(redisClient)
	cachedRepo := cache.NewCachedRepository(repository, cacheStore, cacheTTL)
	client := cache.NewCachedClient(fifa.NewClient(fifaAPIURL), cacheStore, cacheTTL)

	watermillLogger := internallog.NewWatermillAdapter(logger)

	publisher, err := redisstream.NewPublisher(redisstream.PublisherConfig{
		Client:        redisClient,
		DefaultMaxlen: streamMaxLen,
	}, watermillLogger)
	if err != nil {
		internallog.Fatal(logger, "create redis stream publisher", err)
	}

	defer func() {
		_ = publisher.Close()
	}()

	subscriber, err := redisstream.NewSubscriber(redisstream.SubscriberConfig{
		Client:        redisClient,
		ConsumerGroup: consumerGroup,
	}, watermillLogger)
	if err != nil {
		internallog.Fatal(logger, "create redis stream subscriber", err)
	}

	router, err := message.NewRouter(message.RouterConfig{}, watermillLogger)
	if err != nil {
		internallog.Fatal(logger, "create watermill router", err)
	}

	router.AddMiddleware(
		eventadapter.NewFailedEventMiddleware(repository, internalmetrics.NewParkedEventsCounter()).Middleware,
		middleware.Retry{
			MaxRetries:      retryMaxRetries,
			InitialInterval: retryInitialInterval,
			MaxInterval:     retryMaxInterval,
			Multiplier:      retryMultiplier,
			Logger:          watermillLogger,
		}.Middleware,
	)

	backfill := usecase.NewBackfill(client, cachedRepo, eventadapter.NewPublisher(publisher), internallog.NewAdapter(logger))

	router.AddConsumerHandler(
		"backfill_on_ingestion_requested",
		string(event.IngestionRequested),
		subscriber,
		eventadapter.NewIngestionRequestedHandler(backfill).Handle,
	)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	logger.Info("producer listening for ingestion commands",
		"stream", event.IngestionRequested,
		"group", consumerGroup,
	)

	if err := router.Run(ctx); err != nil {
		internallog.Fatal(logger, "run watermill router", err)
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
