package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"almanaque/internal/bootstrap"
	"almanaque/internal/cache"
	"almanaque/internal/database"
	eventadapter "almanaque/internal/event"
	"almanaque/internal/fifa"
	internallog "almanaque/internal/log"
	internalmetrics "almanaque/internal/metrics"
	"almanaque/internal/playerphoto"
	"almanaque/internal/stadiumphoto"
	"almanaque/internal/telemetry"
	"almanaque/pkg/event"
	"almanaque/pkg/job"
	"almanaque/pkg/usecase/admin"
	"almanaque/pkg/usecase/match"
	"almanaque/pkg/usecase/player"
	"almanaque/pkg/usecase/season"
	"almanaque/pkg/usecase/stadium"
	"almanaque/pkg/usecase/stats"
	"almanaque/pkg/usecase/team"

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
	defaultFIFAAPIURL  = "https://api.fifa.com/api/v3"
	defaultFDHAPIURL   = "https://fdh-api.fifa.com/v1"

	// defaultFDHRequestDelay spaces the requests to the fdh-api: it documents no
	// rate limit, and other projects that walk it sleep about two seconds.
	defaultFDHRequestDelay = 2 * time.Second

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

	// uncachedClient embeds *fifa.Client one level deeper than per-key cache
	// decorators so cached methods win Go's selector resolution while uncached
	// FIFA methods promote directly from *fifa.Client without pass-through
	// boilerplate.
	uncachedClient struct {
		*fifa.Client
	}

	backfillClient struct {
		uncachedClient
		*cache.CachedCountriesClient
		*cache.CachedConfederationsClient
		*cache.CachedStatsClient
	}

	stadiumClient struct {
		uncachedClient
		*cache.CachedCityClient
	}

	teamCachedClient struct {
		uncachedClient
		*cache.CachedTeamClient
	}

	seasonSummaryClient struct {
		uncachedClient
		*cache.CachedStatsClient
	}

	// uncachedRepository embeds *database.Postgres one level deeper than
	// per-key cache decorators so cached methods win Go's selector resolution
	// while uncached repository methods promote directly from *database.Postgres
	// without pass-through boilerplate.
	uncachedRepository struct {
		*database.Postgres
	}

	backfillRepository struct {
		uncachedRepository
		*cache.CachedCompetitionRepository
	}

	stadiumRepository struct {
		uncachedRepository
		*cache.CachedCityRepository
	}

	squadRepository struct {
		uncachedRepository
		*cache.CachedPlayerRepository
		*cache.CachedTeamRepository
	}

	teamCachedRepository struct {
		uncachedRepository
		*cache.CachedTeamRepository
	}

	standingRepository struct {
		uncachedRepository
		*cache.CachedSeasonStagesRepository
	}
)

func main() {
	postgresDSN := envOrDefault("POSTGRES_DSN", defaultPostgresDSN)
	redisAddr := envOrDefault("REDIS_ADDR", defaultRedisAddr)
	metricsAddr := envOrDefault("METRICS_ADDR", defaultMetricsAddr)
	fifaAPIURL := envOrDefault("FIFA_API_URL", defaultFIFAAPIURL)
	fdhAPIURL := envOrDefault("FDH_API_URL", defaultFDHAPIURL)
	stadiumImagesDir := envOrDefault("STADIUM_IMAGES_DIR", stadiumphoto.DefaultDir)
	playerImagesDir := envOrDefault("PLAYER_IMAGES_DIR", playerphoto.DefaultDir)

	registry := prometheus.NewRegistry()

	telem, telemErr := telemetry.Setup(context.Background(), "consumer", telemetry.WithGatherer(registry))
	defer telem.Shutdown()

	logger := internallog.New("consumer", telem.LogHandler())
	internallog.OnFatal(telem.Shutdown)

	if telemErr != nil {
		logger.Warn("telemetry disabled", "error", telemErr)
	}

	deps, err := bootstrap.NewDependencies(postgresDSN, redisAddr, bootstrap.WithRedisMetrics(telem.Enabled()))
	if err != nil {
		internallog.Fatal(logger, "initialize dependencies", err)
	}

	defer func() {
		if err := deps.Close(); err != nil {
			logger.Error("close dependencies", "error", err)
		}
	}()

	internallog.OnFatal(func() {
		_ = deps.Close()
		telem.Shutdown()
	})

	repository := deps.Repository
	redisClient := deps.Redis

	httpTransport := telemetry.NewHTTPTransport()
	cacheStore := cache.NewRedisStore(redisClient)
	fifaClient := fifa.NewClient(fifaAPIURL, httpTransport)
	fdhClient := fifa.NewFDHClient(fdhAPIURL, httpTransport)

	fdhDelay := defaultFDHRequestDelay

	if value := os.Getenv("FDH_REQUEST_DELAY"); value != "" {
		parsed, err := time.ParseDuration(value)
		if err != nil || parsed < 0 {
			internallog.Fatal(logger, "parse FDH_REQUEST_DELAY", fmt.Errorf("%q is not a duration of zero or more (e.g. 2s)", value))
		}

		fdhDelay = parsed
	}

	seasonRefreshInterval, err := parseSeasonRefreshInterval(os.Getenv("SEASON_REFRESH_INTERVAL"))
	if err != nil {
		internallog.Fatal(logger, "parse SEASON_REFRESH_INTERVAL", err)
	}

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

	parkedEvents := internalmetrics.NewParkedEventsCounter()
	registry.MustRegister(parkedEvents)

	playerPhotoDownloads := internalmetrics.NewPlayerPhotoDownloads()
	registry.MustRegister(playerPhotoDownloads.Collector())

	playerPhotos := player.NewFetchPlayerPhoto(
		playerphoto.NewStore(playerImagesDir, playerphoto.NewClient(httpTransport)),
		cache.NewPhotoMarker(cacheStore),
	).WithObserver(playerPhotoDownloads)

	// First middleware is outermost: an event republished for another handler
	// is skipped before anything else, the trace span covers every attempt, and
	// a failing handler is retried with backoff first. Only after retries are
	// exhausted is the event parked to failed_event and acked — a poison
	// message can never stall its queue.
	// The step tracker is innermost, so it sees every attempt, and it is told
	// about the parked events to mark their step as failed.
	stepTracker := eventadapter.NewStepTracker(repository, logger)

	router.AddMiddleware(
		eventadapter.TargetMiddleware,
		eventadapter.TraceMiddleware,
		eventadapter.NewFailedEventMiddleware(repository, parkedEvents).WithObserver(stepTracker).Middleware,
		middleware.Retry{
			MaxRetries:      retryMaxRetries,
			InitialInterval: retryInitialInterval,
			MaxInterval:     retryMaxInterval,
			Multiplier:      retryMultiplier,
			Logger:          watermillLogger,
		}.Middleware,
		stepTracker.Middleware,
	)

	metrics.NewPrometheusMetricsBuilder(registry, "fifa_dataset", "consumer").AddPrometheusRouterMetrics(router)

	bindings := append(pipelineBindings(fifaClient, cacheStore, fdhClient, fdhDelay, repository, eventPublisher, playerPhotos, logger), adminBindings(repository, fifaClient,
		stadiumphoto.NewStore(stadiumImagesDir, stadiumphoto.NewClient(httpTransport)),
		playerphoto.NewCommonsStore(playerImagesDir, playerphoto.NewClient(httpTransport)))...)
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

	go refreshSeasons(ctx, seasonRefreshInterval, season.NewRefreshRunning(repository, eventPublisher), logger)

	if err := router.Run(ctx); err != nil {
		internallog.Fatal(logger, "run watermill router", err)
	}
}

// pipelineBindings wires the 25 consumer groups of the ingestion pipeline in
// FK order, starting from INGESTION_REQUESTED (Backfill) through season
// aggregates, match details, match timelines, and player photo downloads.
// See backend/docs/ingestion-pipeline.md (§1) for the full event flow map.
func pipelineBindings(
	fifaClient *fifa.Client,
	cacheStore cache.Store,
	fdhClient *fifa.FDHClient,
	fdhDelay time.Duration,
	repository *database.Postgres,
	eventPublisher *eventadapter.Publisher,
	playerPhotos *player.FetchPlayerPhoto,
	logger *slog.Logger,
) []consumerBinding {
	uncached := uncachedClient{Client: fifaClient}
	statsCache := cache.NewCachedStatsClient(fifaClient, cacheStore, cacheTTL)
	teamCache := teamCachedClient{
		uncachedClient:   uncached,
		CachedTeamClient: cache.NewCachedTeamClient(fifaClient, cacheStore, cacheTTL),
	}

	uncachedRepo := uncachedRepository{Postgres: repository}
	teamRepoCache := cache.NewCachedTeamRepository(repository, cacheStore, cacheTTL)
	playerRepoCache := cache.NewCachedPlayerRepository(repository, cacheStore, cacheTTL)
	stagesRepoCache := cache.NewCachedSeasonStagesRepository(repository, cacheStore, cacheTTL)
	matchDetailsRepo := cache.NewCachedMatchDetailsRepository(repository, cacheStore, cacheTTL)

	teamRepo := teamCachedRepository{
		uncachedRepository:   uncachedRepo,
		CachedTeamRepository: teamRepoCache,
	}

	backfill := admin.NewBackfill(
		backfillClient{
			uncachedClient:             uncached,
			CachedCountriesClient:      cache.NewCachedCountriesClient(fifaClient, cacheStore, cacheTTL),
			CachedConfederationsClient: cache.NewCachedConfederationsClient(fifaClient, cacheStore, cacheTTL),
			CachedStatsClient:          statsCache,
		},
		backfillRepository{
			uncachedRepository:          uncachedRepo,
			CachedCompetitionRepository: cache.NewCachedCompetitionRepository(repository, cacheStore, cacheTTL),
		},
		eventPublisher,
		internallog.NewAdapter(logger),
	).WithSteps(repository)

	// Players the squads endpoint omits are fetched on demand before the rows
	// that point at them are saved.
	ensurePlayers := player.NewEnsurePlayers(
		cache.NewCachedPlayerClient(fifaClient, cacheStore, cacheTTL),
		playerRepoCache,
	)

	stadiumsClient := stadiumClient{
		uncachedClient:   uncached,
		CachedCityClient: cache.NewCachedCityClient(fifaClient, cacheStore, cacheTTL),
	}
	stadiumsRepo := stadiumRepository{
		uncachedRepository:   uncachedRepo,
		CachedCityRepository: cache.NewCachedCityRepository(repository, cacheStore, cacheTTL),
	}
	squadsRepo := squadRepository{
		uncachedRepository:     uncachedRepo,
		CachedPlayerRepository: playerRepoCache,
		CachedTeamRepository:   teamRepoCache,
	}
	standingsRepo := standingRepository{
		uncachedRepository:           uncachedRepo,
		CachedSeasonStagesRepository: stagesRepoCache,
	}
	summaryClient := seasonSummaryClient{
		uncachedClient:    uncached,
		CachedStatsClient: statsCache,
	}
	timelineClient := cache.NewCachedMatchTimelineClient(fifaClient, cacheStore, cacheTTL)

	return []consumerBinding{
		{"backfill_on_ingestion_requested", event.IngestionRequested, "fifa-dataset-backfill",
			eventadapter.NewIngestionRequestedHandler(admin.NewRunIngestion(repository, backfill)).Handle},
		{job.StepStages, event.SeasonSaved, "fifa-dataset-stages",
			eventadapter.NewSeasonEventHandler(season.NewFetchStages(fifaClient, stagesRepoCache, eventPublisher)).Handle},
		{job.StepGroups, event.StagesFetched, "fifa-dataset-groups",
			eventadapter.NewSeasonEventHandler(season.NewFetchGroups(fifaClient, repository, eventPublisher)).Handle},
		{job.StepStadiums, event.GroupsFetched, "fifa-dataset-stadiums",
			eventadapter.NewSeasonEventHandler(stadium.NewFetchStadiums(stadiumsClient, stadiumsRepo, eventPublisher)).Handle},
		{job.StepSquads, event.StadiumsFetched, "fifa-dataset-squads",
			eventadapter.NewSeasonEventHandler(team.NewFetchSquads(teamCache, squadsRepo, eventPublisher)).Handle},
		{job.StepMatches, event.SquadsFetched, "fifa-dataset-matches",
			eventadapter.NewSeasonEventHandler(match.NewFetchMatches(fifaClient, repository, eventPublisher)).Handle},
		{job.StepSeasonSummary, event.MatchesFetched, "fifa-dataset-season-summary",
			eventadapter.NewSeasonEventHandler(season.NewFetchSeasonSummary(summaryClient, repository)).Handle},
		{job.StepStandings, event.MatchesFetched, "fifa-dataset-standings",
			eventadapter.NewSeasonEventHandler(season.NewFetchStandings(fifaClient, standingsRepo)).Handle},
		{job.StepThirdPlace, event.MatchesFetched, "fifa-dataset-third-place",
			eventadapter.NewSeasonEventHandler(season.NewFetchThirdPlaceStandings(fifaClient, repository)).Handle},
		{job.StepTopScorers, event.MatchesFetched, "fifa-dataset-top-scorers",
			eventadapter.NewSeasonEventHandler(stats.NewFetchTopScorers(fifaClient, repository).WithPlayerFallback(ensurePlayers)).Handle},
		{job.StepTopAttempts, event.MatchesFetched, "fifa-dataset-top-attempts",
			eventadapter.NewSeasonEventHandler(stats.NewFetchTopAttempts(fifaClient, repository).WithPlayerFallback(ensurePlayers)).Handle},
		{job.StepTopCards, event.MatchesFetched, "fifa-dataset-top-cards",
			eventadapter.NewSeasonEventHandler(stats.NewFetchTopCards(fifaClient, repository).WithPlayerFallback(ensurePlayers)).Handle},
		{job.StepTopSavers, event.MatchesFetched, "fifa-dataset-top-savers",
			eventadapter.NewSeasonEventHandler(stats.NewFetchTopSavers(fifaClient, repository).WithPlayerFallback(ensurePlayers)).Handle},
		{job.StepSeasonAwards, event.MatchesFetched, "fifa-dataset-season-awards",
			eventadapter.NewSeasonEventHandler(player.NewFetchSeasonAwards(fifaClient, repository).WithPlayerFallback(ensurePlayers)).Handle},
		{job.StepQualifiedTeams, event.MatchesFetched, "fifa-dataset-qualified-teams",
			eventadapter.NewSeasonEventHandler(season.NewFetchQualifiedTeams(teamCache, teamRepo)).Handle},
		{job.StepBroadcasts, event.MatchesFetched, "fifa-dataset-broadcasts",
			eventadapter.NewSeasonEventHandler(match.NewFetchBroadcasts(fifaClient, repository)).Handle},
		{job.StepSeasonStatistics, event.MatchesFetched, "fifa-dataset-season-statistics",
			eventadapter.NewSeasonEventHandler(stats.NewFetchSeasonStatistics(fdhClient, repository).WithDelay(fdhDelay)).Handle},
		// The three match resources are apart so they run at the same time, each
		// paced on its own: about three requests every two seconds in all.
		{job.StepMatchTeamStatistics, event.MatchesFetched, "fifa-dataset-match-team-statistics",
			eventadapter.NewSeasonEventHandler(stats.NewFetchMatchTeamStatistics(fdhClient, repository).WithDelay(fdhDelay)).Handle},
		{job.StepMatchPlayerStatistics, event.MatchesFetched, "fifa-dataset-match-player-statistics",
			eventadapter.NewSeasonEventHandler(stats.NewFetchMatchPlayerStatistics(fdhClient, repository).WithDelay(fdhDelay)).Handle},
		{job.StepMatchPowerRanking, event.MatchesFetched, "fifa-dataset-match-power-ranking",
			eventadapter.NewSeasonEventHandler(stats.NewFetchMatchPowerRanking(fdhClient, repository).WithDelay(fdhDelay)).Handle},
		{job.StepPlayerPhotos, event.MatchesFetched, "fifa-dataset-player-photos",
			eventadapter.NewSeasonEventHandler(player.NewFetchPlayerPhotos(fifaClient, repository, eventPublisher)).Handle},
		{job.StepCoaches, event.MatchesFetched, "fifa-dataset-coaches",
			eventadapter.NewSeasonEventHandler(team.NewFetchCoaches(teamCache, teamRepo)).Handle},
		{"download_player_photo_on_player_photo_saved", event.PlayerPhotoSaved, "fifa-dataset-player-photo-download",
			eventadapter.NewPlayerPhotoHandler(playerPhotos).Handle},
		{"fetch_match_details_on_match_saved", event.MatchSaved, "fifa-dataset-match-details",
			eventadapter.NewMatchSavedHandler(match.NewFetchMatchDetails(fifaClient, matchDetailsRepo).WithPlayerFallback(ensurePlayers)).Handle},
		{"fetch_match_timeline_on_match_saved", event.MatchSaved, "fifa-dataset-match-timeline",
			eventadapter.NewMatchSavedHandler(match.NewFetchMatchTimeline(timelineClient, repository).WithPlayerFallback(ensurePlayers)).Handle},
	}
}

// adminBindings wires the 5 consumer groups of the commands the admin API
// publishes, which run outside the ingestion chain (see
// backend/docs/ingestion-pipeline.md §1).
// The rankings and the broadcasts are read straight from FIFA: they change on their
// own schedule and the ingestion cache would serve a stale publication.
func adminBindings(
	repository *database.Postgres, fifaClient *fifa.Client, photos admin.StadiumPhotoStore, playerPhotos admin.PlayerPhotoStore,
) []consumerBinding {
	return []consumerBinding{
		{"recompute_season_stats_on_requested", event.SeasonStatsRecomputeRequested, "fifa-dataset-season-stats-recompute",
			eventadapter.NewSeasonStatsRecomputeRequestedHandler(admin.NewRunSeasonStatsRecompute(repository)).Handle},
		{"download_stadium_photos_on_requested", event.StadiumPhotosDownloadRequested, "fifa-dataset-stadium-photos",
			eventadapter.NewStadiumPhotosDownloadRequestedHandler(admin.NewRunStadiumPhotosDownload(repository, photos)).Handle},
		{"download_player_photos_on_requested", event.PlayerPhotosDownloadRequested, "fifa-dataset-player-photos-commons",
			eventadapter.NewPlayerPhotosDownloadRequestedHandler(admin.NewRunPlayerPhotosDownload(repository, playerPhotos)).Handle},
		{"refresh_broadcasts_on_requested", event.BroadcastsRefreshRequested, "fifa-dataset-broadcasts-refresh",
			eventadapter.NewBroadcastsRefreshRequestedHandler(admin.NewRunBroadcastsRefresh(fifaClient, repository)).Handle},
		{"refresh_team_rankings_on_requested", event.TeamRankingsRefreshRequested, "fifa-dataset-team-rankings",
			eventadapter.NewTeamRankingsRefreshRequestedHandler(admin.NewRunTeamRankingsRefresh(fifaClient, repository)).Handle},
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
