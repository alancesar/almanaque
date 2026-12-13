package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"fifa-dataset/internal/bootstrap"
	"fifa-dataset/internal/cache"
	"fifa-dataset/internal/database"
	eventadapter "fifa-dataset/internal/event"
	"fifa-dataset/internal/fifa"
	internallog "fifa-dataset/internal/log"
	internalmetrics "fifa-dataset/internal/metrics"
	"fifa-dataset/pkg/event"
	"fifa-dataset/pkg/usecase"

	"github.com/ThreeDotsLabs/watermill-redisstream/pkg/redisstream"
	"github.com/ThreeDotsLabs/watermill/components/metrics"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/ThreeDotsLabs/watermill/message/router/middleware"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

const (
	defaultPostgresDSN = "host=localhost user=fifa password=fifa dbname=fifa port=5432 sslmode=disable"
	defaultRedisAddr   = "localhost:6379"
	defaultMetricsAddr = ":2112"
	defaultLokiPushURL = "http://localhost:3100/loki/api/v1/push"
	defaultFIFAAPIURL  = "https://api.fifa.com/api/v3"

	metricsReadHeaderTimeout = 5 * time.Second
	shutdownTimeout          = 10 * time.Second

	// cacheTTL keeps Redis ingestion cache entries alive for a full backfill
	// run and its retries without holding stale data indefinitely.
	cacheTTL = 30 * time.Minute

	// streamMaxLen caps every stream via approximate XADD MAXLEN trimming so
	// always-publish re-runs don't grow Redis unboundedly.
	streamMaxLen = 100_000

	retryMaxRetries      = 5
	retryInitialInterval = time.Second
	retryMaxInterval     = 30 * time.Second
	retryMultiplier      = 2
)

type (
	consumerBinding struct {
		handlerName string
		stream      event.Type
		group       string
		handler     message.NoPublishHandlerFunc
	}
)

func main() {
	postgresDSN := envOrDefault("POSTGRES_DSN", defaultPostgresDSN)
	redisAddr := envOrDefault("REDIS_ADDR", defaultRedisAddr)
	metricsAddr := envOrDefault("METRICS_ADDR", defaultMetricsAddr)
	lokiPushURL := envOrDefault("LOKI_PUSH_URL", defaultLokiPushURL)
	fifaAPIURL := envOrDefault("FIFA_API_URL", defaultFIFAAPIURL)

	logger := internallog.New("consumer", lokiPushURL)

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

	eventPublisher := eventadapter.NewPublisher(publisher)

	router, err := message.NewRouter(message.RouterConfig{}, watermillLogger)
	if err != nil {
		internallog.Fatal(logger, "create watermill router", err)
	}

	registry := prometheus.NewRegistry()
	parkedEvents := internalmetrics.NewParkedEventsCounter()
	registry.MustRegister(parkedEvents)

	// First middleware is outermost: a failing handler is retried with
	// backoff first, and only after retries are exhausted is the event parked
	// to failed_event and acked — a poison message can never stall its queue.
	router.AddMiddleware(
		eventadapter.NewFailedEventMiddleware(repository, parkedEvents).Middleware,
		middleware.Retry{
			MaxRetries:      retryMaxRetries,
			InitialInterval: retryInitialInterval,
			MaxInterval:     retryMaxInterval,
			Multiplier:      retryMultiplier,
			Logger:          watermillLogger,
		}.Middleware,
	)

	metrics.NewPrometheusMetricsBuilder(registry, "fifa_dataset", "consumer").AddPrometheusRouterMetrics(router)

	bindings := append(pipelineBindings(client, cachedRepo, eventPublisher, logger), adminBindings(repository)...)
	streamGroups := make([]internalmetrics.StreamGroup, 0, len(bindings))

	for _, b := range bindings {
		subscriber, err := redisstream.NewSubscriber(redisstream.SubscriberConfig{
			Client:        redisClient,
			ConsumerGroup: b.group,
		}, watermillLogger)
		if err != nil {
			internallog.Fatal(logger, "create redis stream subscriber", err, "group", b.group)
		}

		streamGroups = append(streamGroups, internalmetrics.StreamGroup{Stream: string(b.stream), Group: b.group})
		router.AddConsumerHandler(b.handlerName, string(b.stream), subscriber, b.handler)
	}

	registry.MustRegister(internalmetrics.NewStreamCollector(redisClient, streamGroups...))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	startMetricsServer(ctx, metricsAddr, registry, logger)

	if err := router.Run(ctx); err != nil {
		internallog.Fatal(logger, "run watermill router", err)
	}
}

// pipelineBindings wires the 15 consumer groups of the ingestion pipeline in
// FK order, starting from INGESTION_REQUESTED (Backfill) through season
// aggregates, match details and match timelines.
func pipelineBindings(
	client *cache.CachedClient,
	cachedRepo *cache.CachedRepository,
	eventPublisher *eventadapter.Publisher,
	logger *slog.Logger,
) []consumerBinding {
	// INGEST_INCLUDE_UPCOMING=true also loads seasons that have not started.
	includeUpcoming := envOrDefault("INGEST_INCLUDE_UPCOMING", "false") == "true"
	backfill := usecase.NewBackfill(client, cachedRepo, eventPublisher, internallog.NewAdapter(logger),
		usecase.WithUpcoming(includeUpcoming))

	return []consumerBinding{
		{"backfill_on_ingestion_requested", event.IngestionRequested, "fifa-dataset-backfill",
			eventadapter.NewIngestionRequestedHandler(backfill).Handle},
		{"fetch_stages_on_season_saved", event.SeasonSaved, "fifa-dataset-stages",
			eventadapter.NewSeasonEventHandler(usecase.NewFetchStages(client, cachedRepo, eventPublisher)).Handle},
		{"fetch_groups_on_stages_fetched", event.StagesFetched, "fifa-dataset-groups",
			eventadapter.NewSeasonEventHandler(usecase.NewFetchGroups(client, cachedRepo, eventPublisher)).Handle},
		{"fetch_stadiums_on_groups_fetched", event.GroupsFetched, "fifa-dataset-stadiums",
			eventadapter.NewSeasonEventHandler(usecase.NewFetchStadiums(client, cachedRepo, eventPublisher)).Handle},
		{"fetch_squads_on_stadiums_fetched", event.StadiumsFetched, "fifa-dataset-squads",
			eventadapter.NewSeasonEventHandler(usecase.NewFetchSquads(client, cachedRepo, eventPublisher)).Handle},
		{"fetch_matches_on_squads_fetched", event.SquadsFetched, "fifa-dataset-matches",
			eventadapter.NewSeasonEventHandler(usecase.NewFetchMatches(client, cachedRepo, eventPublisher)).Handle},
		{"fetch_season_summary_on_matches_fetched", event.MatchesFetched, "fifa-dataset-season-summary",
			eventadapter.NewSeasonEventHandler(usecase.NewFetchSeasonSummary(client, cachedRepo)).Handle},
		{"fetch_standings_on_matches_fetched", event.MatchesFetched, "fifa-dataset-standings",
			eventadapter.NewSeasonEventHandler(usecase.NewFetchStandings(client, cachedRepo)).Handle},
		{"fetch_top_scorers_on_matches_fetched", event.MatchesFetched, "fifa-dataset-top-scorers",
			eventadapter.NewSeasonEventHandler(usecase.NewFetchTopScorers(client, cachedRepo)).Handle},
		{"fetch_top_attempts_on_matches_fetched", event.MatchesFetched, "fifa-dataset-top-attempts",
			eventadapter.NewSeasonEventHandler(usecase.NewFetchTopAttempts(client, cachedRepo)).Handle},
		{"fetch_top_cards_on_matches_fetched", event.MatchesFetched, "fifa-dataset-top-cards",
			eventadapter.NewSeasonEventHandler(usecase.NewFetchTopCards(client, cachedRepo)).Handle},
		{"fetch_top_savers_on_matches_fetched", event.MatchesFetched, "fifa-dataset-top-savers",
			eventadapter.NewSeasonEventHandler(usecase.NewFetchTopSavers(client, cachedRepo)).Handle},
		{"fetch_season_awards_on_matches_fetched", event.MatchesFetched, "fifa-dataset-season-awards",
			eventadapter.NewSeasonEventHandler(usecase.NewFetchSeasonAwards(client, cachedRepo)).Handle},
		{"fetch_match_details_on_match_saved", event.MatchSaved, "fifa-dataset-match-details",
			eventadapter.NewMatchSavedHandler(usecase.NewFetchMatchDetails(client, cachedRepo)).Handle},
		{"fetch_match_timeline_on_match_saved", event.MatchSaved, "fifa-dataset-match-timeline",
			eventadapter.NewMatchSavedHandler(usecase.NewFetchMatchTimeline(client, cachedRepo)).Handle},
	}
}

// adminBindings wires the consumer groups of the commands the admin API
// publishes, which run outside the ingestion chain.
func adminBindings(repository *database.Postgres) []consumerBinding {
	return []consumerBinding{
		{"recompute_season_stats_on_requested", event.SeasonStatsRecomputeRequested, "fifa-dataset-season-stats-recompute",
			eventadapter.NewSeasonStatsRecomputeRequestedHandler(usecase.NewRunSeasonStatsRecompute(repository)).Handle},
	}
}

func startMetricsServer(ctx context.Context, addr string, registry *prometheus.Registry, logger *slog.Logger) {
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.HandlerFor(registry, promhttp.HandlerOpts{}))

	server := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: metricsReadHeaderTimeout,
	}

	go func() {
		<-ctx.Done()

		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			logger.Error("shut down metrics server", "error", err)
		}
	}()

	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("metrics server stopped", "error", err)
		}
	}()
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
