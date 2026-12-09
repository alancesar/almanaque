package main

import (
	"context"
	"net/http"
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
	"github.com/ThreeDotsLabs/watermill/components/metrics"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/ThreeDotsLabs/watermill/message/router/middleware"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

const (
	postgresDSN = "host=localhost user=fifa password=fifa dbname=fifa port=5432 sslmode=disable"
	redisAddr   = "localhost:6379"
	metricsAddr = ":2112"
	lokiPushURL = "http://localhost:3100/loki/api/v1/push"

	metricsReadHeaderTimeout = 5 * time.Second

	// cacheTTL keeps Redis ingestion cache entries alive for a full backfill
	// run and its retries without holding stale data indefinitely.
	cacheTTL = 30 * time.Minute

	// streamMaxLen caps every stream via approximate XADD MAXLEN trimming so
	// always-publish re-runs don't grow Redis unboundedly.
	streamMaxLen = 100_000
)

func main() {
	logger := internallog.New("consumer", lokiPushURL)

	repository, redisClient, err := bootstrap.NewDependencies(postgresDSN, redisAddr)
	if err != nil {
		internallog.Fatal(logger, "initialize dependencies", err)
	}

	cacheStore := cache.NewRedisStore(redisClient)
	cachedRepo := cache.NewCachedRepository(repository, cacheStore, cacheTTL)
	client := cache.NewCachedClient(fifa.NewClient("https://api.fifa.com/api/v3"), cacheStore, cacheTTL)

	watermillLogger := internallog.NewWatermillAdapter(logger)

	publisher, err := redisstream.NewPublisher(redisstream.PublisherConfig{
		Client:        redisClient,
		DefaultMaxlen: streamMaxLen,
	}, watermillLogger)
	if err != nil {
		internallog.Fatal(logger, "create redis stream publisher", err)
	}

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
			MaxRetries:      5,
			InitialInterval: time.Second,
			MaxInterval:     30 * time.Second,
			Multiplier:      2,
			Logger:          watermillLogger,
		}.Middleware,
	)

	metrics.NewPrometheusMetricsBuilder(registry, "fifa_dataset", "consumer").AddPrometheusRouterMetrics(router)

	// The pipeline: one consumer group per stream, each handler a usecase
	// that publishes the next event in the chain. The order of the streams
	// mirrors the schema's FK order — that is what makes orphan FKs
	// impossible when consuming. Match details and the match timeline are two
	// consumer groups on the same match-saved stream, so they run in
	// parallel: neither table references the other.
	consumers := []struct {
		handlerName string
		stream      event.Type
		group       string
		handler     message.NoPublishHandlerFunc
	}{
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
		{"fetch_match_details_on_match_saved", event.MatchSaved, "fifa-dataset-match-details",
			eventadapter.NewMatchSavedHandler(usecase.NewFetchMatchDetails(client, cachedRepo)).Handle},
		{"fetch_match_timeline_on_match_saved", event.MatchSaved, "fifa-dataset-match-timeline",
			eventadapter.NewMatchSavedHandler(usecase.NewFetchMatchTimeline(client, cachedRepo)).Handle},
	}

	streamGroups := make([]internalmetrics.StreamGroup, 0, len(consumers))
	for _, c := range consumers {
		subscriber, err := redisstream.NewSubscriber(redisstream.SubscriberConfig{
			Client:        redisClient,
			ConsumerGroup: c.group,
		}, watermillLogger)
		if err != nil {
			internallog.Fatal(logger, "create redis stream subscriber", err, "group", c.group)
		}

		streamGroups = append(streamGroups, internalmetrics.StreamGroup{Stream: string(c.stream), Group: c.group})
		router.AddConsumerHandler(c.handlerName, string(c.stream), subscriber, c.handler)
	}
	registry.MustRegister(internalmetrics.NewStreamCollector(redisClient, streamGroups...))

	go func() {
		mux := http.NewServeMux()
		mux.Handle("/metrics", promhttp.HandlerFor(registry, promhttp.HandlerOpts{}))

		server := &http.Server{
			Addr:              metricsAddr,
			Handler:           mux,
			ReadHeaderTimeout: metricsReadHeaderTimeout,
		}

		if err := server.ListenAndServe(); err != nil {
			logger.Error("metrics server stopped", "error", err)
		}
	}()

	if err := router.Run(context.Background()); err != nil {
		internallog.Fatal(logger, "run watermill router", err)
	}
}
