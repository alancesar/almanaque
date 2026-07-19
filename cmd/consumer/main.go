package main

import (
	"context"
	"fifa-dataset/internal/bootstrap"
	eventadapter "fifa-dataset/internal/event"
	"fifa-dataset/internal/fifa"
	internallog "fifa-dataset/internal/log"
	internalmetrics "fifa-dataset/internal/metrics"
	"fifa-dataset/pkg/event"
	"fifa-dataset/pkg/usecase"
	"net/http"

	"github.com/ThreeDotsLabs/watermill-redisstream/pkg/redisstream"
	"github.com/ThreeDotsLabs/watermill/components/metrics"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

const (
	postgresDSN   = "host=localhost user=fifa password=fifa dbname=fifa port=5432 sslmode=disable"
	redisAddr     = "localhost:6379"
	consumerGroup = "fifa-dataset-match-details"
	metricsAddr   = ":2112"
	lokiPushURL   = "http://localhost:3100/loki/api/v1/push"
)

func main() {
	logger := internallog.New("consumer", lokiPushURL)

	repository, redisClient, err := bootstrap.NewDependencies(postgresDSN, redisAddr)
	if err != nil {
		logger.Fatal().Err(err).Msg("initialize dependencies")
	}

	client := fifa.NewClient("https://api.fifa.com/api/v3")
	fetchMatchDetails := usecase.NewFetchMatchDetails(client, repository)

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

	router.AddMiddleware(eventadapter.NewFailedEventMiddleware(repository).Middleware)

	registry := prometheus.NewRegistry()
	registry.MustRegister(internalmetrics.NewStreamCollector(redisClient, string(event.MatchSaved), consumerGroup))
	metrics.NewPrometheusMetricsBuilder(registry, "fifa_dataset", "consumer").AddPrometheusRouterMetrics(router)

	go func() {
		mux := http.NewServeMux()
		mux.Handle("/metrics", promhttp.HandlerFor(registry, promhttp.HandlerOpts{}))

		if err := http.ListenAndServe(metricsAddr, mux); err != nil {
			logger.Error().Err(err).Msg("metrics server stopped")
		}
	}()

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
