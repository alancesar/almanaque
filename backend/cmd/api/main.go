package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"almanaque/internal/adminevents"
	"almanaque/internal/auth"
	"almanaque/internal/bootstrap"
	eventadapter "almanaque/internal/event"
	"almanaque/internal/featureflag"
	"almanaque/internal/fifa"
	"almanaque/internal/handler"
	"almanaque/internal/handler/admin"
	"almanaque/internal/handler/competition"
	"almanaque/internal/handler/match"
	"almanaque/internal/handler/player"
	"almanaque/internal/handler/season"
	"almanaque/internal/handler/stadium"
	"almanaque/internal/handler/team"
	internallog "almanaque/internal/log"
	"almanaque/internal/playerphoto"
	"almanaque/internal/router"
	"almanaque/internal/stadiumphoto"
	"almanaque/internal/telemetry"
	"almanaque/pkg/usecase"

	"github.com/ThreeDotsLabs/watermill-redisstream/pkg/redisstream"
)

const (
	defaultPostgresDSN = "host=localhost user=fifa password=fifa dbname=fifa port=5432 sslmode=disable"
	defaultRedisAddr   = "localhost:6379"
	defaultAPIAddr     = ":8080"
	defaultFIFAAPIURL  = "https://api.fifa.com/api/v3"

	readHeaderTimeout = 5 * time.Second
	shutdownTimeout   = 10 * time.Second

	// streamMaxLen caps every stream via approximate XADD MAXLEN trimming so
	// repeated ingestion commands don't grow Redis unboundedly.
	streamMaxLen = 100_000
)

func main() {
	postgresDSN := envOrDefault("POSTGRES_DSN", defaultPostgresDSN)
	redisAddr := envOrDefault("REDIS_ADDR", defaultRedisAddr)
	apiAddr := envOrDefault("API_ADDR", defaultAPIAddr)
	fifaAPIURL := envOrDefault("FIFA_API_URL", defaultFIFAAPIURL)
	stadiumImagesDir := envOrDefault("STADIUM_IMAGES_DIR", stadiumphoto.DefaultDir)
	playerImagesDir := envOrDefault("PLAYER_IMAGES_DIR", playerphoto.DefaultDir)

	telem, telemErr := telemetry.Setup(context.Background(), "api")
	defer telem.Shutdown()

	logger := internallog.New("api", telem.LogHandler())
	internallog.OnFatal(telem.Shutdown)

	if telemErr != nil {
		logger.Warn("telemetry disabled", "error", telemErr)
	}

	adminAuth, err := auth.NewService(auth.ConfigFromEnv(os.Getenv), logger)
	if err != nil {
		internallog.Fatal(logger, "configure admin auth", err)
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

	publisher, err := redisstream.NewPublisher(redisstream.PublisherConfig{
		Client:        redisClient,
		DefaultMaxlen: streamMaxLen,
	}, internallog.NewWatermillAdapter(logger))
	if err != nil {
		internallog.Fatal(logger, "create redis stream publisher", err)
	}

	defer func() {
		_ = publisher.Close()
	}()

	flags := featureflag.NewFlags(repository)
	defer flags.Close()

	visibility := usecase.NewSeasonVisibility(repository, flags)

	httpTransport := telemetry.NewHTTPTransport()
	fifaClient := fifa.NewClient(fifaAPIURL, httpTransport)
	eventPublisher := eventadapter.NewPublisher(publisher)
	responder := handler.NewResponder(logger)
	requestSeasonStats := usecase.NewRequestSeasonStatsRecompute(repository, eventPublisher)
	stadiumPhotos := stadiumphoto.NewStore(stadiumImagesDir, stadiumphoto.NewClient(httpTransport))

	adminEvents := adminevents.NewHub(adminevents.PostgresListener(postgresDSN), logger)

	api := router.New(logger, router.Routes{
		Admin: admin.NewHandler(responder,
			usecase.NewListAvailableCompetitions(fifaClient, repository, repository),
			usecase.NewRequestIngestion(repository, eventPublisher),
			usecase.NewGetIngestionRun(repository),
			admin.SeasonStats{
				Lister:       usecase.NewListSeasonStatsStatus(repository),
				Requester:    requestSeasonStats,
				AllRequester: usecase.NewRequestAllSeasonStatsRecompute(requestSeasonStats, repository),
			},
			admin.StadiumPhotos{
				Lister:    usecase.NewListSeasonStadiumPhotos(repository, stadiumPhotos),
				Requester: usecase.NewRequestStadiumPhotosDownload(repository, eventPublisher),
			},
			admin.TeamRankings{
				Getter:    usecase.NewGetTeamRankingsStatus(repository),
				Requester: usecase.NewRequestTeamRankingsRefresh(repository, eventPublisher),
			},
			admin.FeatureFlags{
				Lister: usecase.NewListFeatureFlags(repository),
				Setter: usecase.NewSetFeatureFlag(flags),
			},
		).WithBroadcasts(admin.Broadcasts{
			Lister:    usecase.NewListSeasonBroadcasts(repository),
			Requester: usecase.NewRequestBroadcastsRefresh(repository, eventPublisher),
			Countries: usecase.NewListBroadcastCountries(repository),
			Adder:     usecase.NewAddBroadcastCountry(repository),
			Remover:   usecase.NewRemoveBroadcastCountry(repository),
		}).WithSubstitutionReviews(admin.SubstitutionReviews{
			Lister:   usecase.NewListSubstitutionReviews(repository),
			Resolver: usecase.NewResolveSubstitutionReview(repository),
		}).WithEvents(adminEvents).Routes(),
		AdminAuth:  adminAuth.Routes(),
		AdminGuard: adminAuth.RequireAdmin,
		Competitions: competition.NewHandler(responder,
			usecase.NewListCompetitions(repository),
			usecase.NewListSeasons(repository, visibility),
		).Routes(),
		Seasons: season.NewHandler(responder, visibility, season.Usecases{
			Overview:       usecase.NewGetSeasonOverview(repository),
			TopScorers:     usecase.NewListTopScorers(repository),
			TopAssists:     usecase.NewListTopAssists(repository),
			TopAttempts:    usecase.NewListTopAttempts(repository),
			TopCards:       usecase.NewListTopCards(repository),
			TopSavers:      usecase.NewListTopSavers(repository),
			Awards:         usecase.NewListSeasonAwards(repository),
			Standings:      usecase.NewGetGroupStandings(repository),
			ThirdPlace:     usecase.NewListThirdPlaceStandings(repository),
			Bracket:        usecase.NewGetKnockoutBracket(repository),
			Matches:        usecase.NewListMatches(repository),
			Teams:          usecase.NewListTeams(repository),
			Stadiums:       usecase.NewListStadiums(repository),
			PlayerRankings: usecase.NewListSeasonPlayerRanking(repository),
			TeamRankings:   usecase.NewListSeasonTeamRanking(repository),
			TeamProfiles:   usecase.NewListSeasonTeamProfiles(repository),
			PowerRanking:   usecase.NewListSeasonPowerRanking(repository),
			Probabilities:  usecase.NewListMatchProbabilities(repository),
		}).Routes(),
		Stadiums: stadium.NewHandler(responder, usecase.NewGetStadium(repository), stadiumImagesDir).Routes(),
		Matches: match.NewHandler(responder, visibility,
			usecase.NewGetMatch(repository),
			usecase.NewGetMatchDetails(repository),
			usecase.NewGetMatchTimeline(repository),
			usecase.NewGetMatchStatistics(repository),
		).WithBroadcasts(usecase.NewGetMatchBroadcasts(repository)).Routes(),
		Teams: team.NewHandler(responder, visibility,
			usecase.NewListStoredTeams(repository),
			usecase.NewGetTeam(repository),
			usecase.NewGetSquad(repository),
			usecase.NewGetHeadToHead(repository),
			usecase.NewListTeamSummaries(repository),
			usecase.NewGetTeamHistory(repository),
		).WithCoaches(usecase.NewListTeamCoaches(repository)).Routes(),
		Players: player.NewHandler(responder,
			usecase.NewListAwards(repository),
			usecase.NewGetPlayerProfile(repository),
			usecase.NewSearchPlayers(repository),
			usecase.NewGetPlayerSeasonStats(repository, visibility),
		).WithPhotos(playerImagesDir).Routes(),
	})

	server := &http.Server{
		Addr:              apiAddr,
		Handler:           api,
		ReadHeaderTimeout: readHeaderTimeout,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go adminEvents.Run(ctx)

	go func() {
		<-ctx.Done()

		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			logger.Error("shut down api server", "error", err)
		}
	}()

	logger.Info("api listening", "addr", apiAddr)

	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		internallog.Fatal(logger, "serve api", err)
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
