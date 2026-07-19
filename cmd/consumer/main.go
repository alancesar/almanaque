package main

import (
	"context"
	"fifa-dataset/internal/database"
	eventadapter "fifa-dataset/internal/event"
	"fifa-dataset/internal/fifa"
	internalmetrics "fifa-dataset/internal/metrics"
	"fifa-dataset/pkg/event"
	"fifa-dataset/pkg/usecase"
	"net/http"
	"os"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill-redisstream/pkg/redisstream"
	"github.com/ThreeDotsLabs/watermill/components/metrics"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

const (
	redisAddr     = "localhost:6379"
	consumerGroup = "fifa-dataset-match-details"
	metricsAddr   = ":2112"
)

func main() {
	logger := zerolog.New(zerolog.ConsoleWriter{Out: os.Stdout}).
		With().
		Timestamp().
		Str("service", "consumer").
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
	fetchMatchDetails := usecase.NewFetchMatchDetails(client, repository)

	redisClient := redis.NewClient(&redis.Options{Addr: redisAddr})
	watermillLogger := NewWatermillAdapter(logger)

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
