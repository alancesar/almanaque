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
	"almanaque/internal/cache"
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
	adminuc "almanaque/pkg/usecase/admin"
	competitionuc "almanaque/pkg/usecase/competition"
	matchuc "almanaque/pkg/usecase/match"
	playeruc "almanaque/pkg/usecase/player"
	seasonuc "almanaque/pkg/usecase/season"
	stadiumuc "almanaque/pkg/usecase/stadium"
	statsuc "almanaque/pkg/usecase/stats"
	teamuc "almanaque/pkg/usecase/team"

	"github.com/ThreeDotsLabs/watermill-redisstream/pkg/redisstream"
)

const (
	defaultPostgresDSN = "host=localhost user=fifa password=fifa dbname=fifa port=5432 sslmode=disable"
	defaultRedisAddr   = "localhost:6379"
	defaultAPIAddr     = ":8080"
	defaultFIFAAPIURL  = "https://api.fifa.com/api/v3"

	readHeaderTimeout = 5 * time.Second
	shutdownTimeout   = 10 * time.Second

	// internationalMatchesTTL is how long FIFA's list of matches between two
	// teams is kept: it only changes when they play each other again.
	internationalMatchesTTL = 24 * time.Hour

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

	visibility := seasonuc.NewVisibility(repository, flags)

	httpTransport := telemetry.NewHTTPTransport()
	fifaClient := fifa.NewClient(fifaAPIURL, httpTransport)
	eventPublisher := eventadapter.NewPublisher(publisher)
	responder := handler.NewResponder(logger)
	requestSeasonStats := adminuc.NewRequestSeasonStatsRecompute(repository, eventPublisher)
	stadiumPhotos := stadiumphoto.NewStore(stadiumImagesDir, stadiumphoto.NewClient(httpTransport))

	playerPhotos := playerphoto.NewCommonsStore(playerImagesDir, playerphoto.NewClient(httpTransport))

	adminEvents := adminevents.NewHub(adminevents.PostgresListener(postgresDSN), logger)

	api := router.New(logger, router.Routes{
		Admin: admin.NewHandler(responder,
			adminuc.NewListAvailableCompetitions(fifaClient, repository, repository),
			adminuc.NewRequestIngestion(repository, eventPublisher),
			adminuc.NewGetIngestionRun(repository),
			admin.SeasonStats{
				Lister:       adminuc.NewListSeasonStatsStatus(repository),
				Requester:    requestSeasonStats,
				AllRequester: adminuc.NewRequestAllSeasonStatsRecompute(requestSeasonStats, repository),
			},
			admin.StadiumPhotos{
				Lister:    adminuc.NewListSeasonStadiumPhotos(repository, stadiumPhotos),
				Requester: adminuc.NewRequestStadiumPhotosDownload(repository, eventPublisher),
				Importer:  adminuc.NewImportStadiums(repository, eventPublisher),
			},
			admin.TeamRankings{
				Getter:    adminuc.NewGetTeamRankingsStatus(repository),
				Requester: adminuc.NewRequestTeamRankingsRefresh(repository, eventPublisher),
			},
			admin.FeatureFlags{
				Lister: adminuc.NewListFeatureFlags(repository),
				Setter: adminuc.NewSetFeatureFlag(flags),
			},
		).WithBroadcasts(admin.Broadcasts{
			Lister:    adminuc.NewListSeasonBroadcasts(repository),
			Requester: adminuc.NewRequestBroadcastsRefresh(repository, eventPublisher),
			Countries: adminuc.NewListBroadcastCountries(repository),
			Adder:     adminuc.NewAddBroadcastCountry(repository),
			Remover:   adminuc.NewRemoveBroadcastCountry(repository),
		}).WithSubstitutionReviews(admin.SubstitutionReviews{
			Lister:   adminuc.NewListSubstitutionReviews(repository),
			Resolver: adminuc.NewResolveSubstitutionReview(repository),
		}).WithFailedEvents(admin.FailedEvents{
			Lister:      adminuc.NewListFailedEvents(repository),
			Republisher: adminuc.NewRepublishFailedEvent(repository, eventPublisher),
			Discarder:   adminuc.NewDiscardFailedEvent(repository),
		}).WithPlayerNames(adminuc.NewImportPlayerNames(repository)).WithPlayerPhotos(admin.PlayerPhotos{
			Getter:    adminuc.NewGetPlayerPhotosStatus(repository, playerPhotos),
			Importer:  adminuc.NewImportPlayerPhotos(repository, eventPublisher),
			Requester: adminuc.NewRequestPlayerPhotosDownload(repository, eventPublisher),
		}).WithEvents(adminEvents).Routes(),
		AdminAuth:  adminAuth.Routes(),
		AdminGuard: adminAuth.RequireAdmin,
		Competitions: competition.NewHandler(responder,
			competitionuc.NewListCompetitions(repository),
			seasonuc.NewListSeasons(repository, visibility),
		).Routes(),
		Seasons: season.NewHandler(responder, visibility, season.Usecases{
			Overview:       seasonuc.NewGetSeasonOverview(repository),
			TopScorers:     statsuc.NewListTopScorers(repository),
			TopAssists:     statsuc.NewListTopAssists(repository),
			TopAttempts:    statsuc.NewListTopAttempts(repository),
			TopCards:       statsuc.NewListTopCards(repository),
			TopSavers:      statsuc.NewListTopSavers(repository),
			Awards:         playeruc.NewListSeasonAwards(repository),
			Standings:      seasonuc.NewGetGroupStandings(repository),
			ThirdPlace:     seasonuc.NewListThirdPlaceStandings(repository),
			Bracket:        seasonuc.NewGetKnockoutBracket(repository),
			Matches:        matchuc.NewListMatches(repository),
			Teams:          seasonuc.NewListTeams(repository),
			Stadiums:       stadiumuc.NewListStadiums(repository),
			PlayerRankings: statsuc.NewListSeasonPlayerRanking(repository),
			TeamRankings:   statsuc.NewListSeasonTeamRanking(repository),
			TeamProfiles:   statsuc.NewListSeasonTeamProfiles(repository),
			PowerRanking:   statsuc.NewListSeasonPowerRanking(repository),
			Probabilities:  matchuc.NewListMatchProbabilities(repository),
		}).Routes(),
		Stadiums: stadium.NewHandler(responder, stadiumuc.NewGetStadium(repository), stadiumuc.NewHasPhoto(repository), stadiumImagesDir).Routes(),
		Matches: match.NewHandler(responder, visibility,
			matchuc.NewGetMatch(repository),
			matchuc.NewGetMatchDetails(repository),
			matchuc.NewGetMatchTimeline(repository),
			statsuc.NewGetMatchStatistics(repository),
		).WithBroadcasts(matchuc.NewGetMatchBroadcasts(repository)).Routes(),
		Teams: team.NewHandler(responder, visibility,
			teamuc.NewListStoredTeams(repository),
			teamuc.NewGetTeam(repository),
			teamuc.NewGetSquad(repository),
			teamuc.NewGetHeadToHead(repository),
			teamuc.NewListTeamSummaries(repository),
			teamuc.NewGetTeamHistory(repository),
		).WithCoaches(teamuc.NewListTeamCoaches(repository)).
			WithInternationalHeadToHead(teamuc.NewGetInternationalHeadToHead(repository,
				cache.NewCachedInternationalMatchesClient(fifaClient, cache.NewRedisStore(redisClient), internationalMatchesTTL),
			)).Routes(),
		Players: player.NewHandler(responder,
			playeruc.NewListAwards(repository),
			playeruc.NewGetPlayerProfile(repository),
			playeruc.NewSearchPlayers(repository),
			playeruc.NewGetPlayerSeasonStats(repository, visibility),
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
