package main

import (
	"context"
	"errors"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"fifa-dataset/internal/bootstrap"
	"fifa-dataset/internal/handler"
	"fifa-dataset/internal/handler/competition"
	"fifa-dataset/internal/handler/match"
	"fifa-dataset/internal/handler/season"
	"fifa-dataset/internal/handler/team"
	internallog "fifa-dataset/internal/log"
	"fifa-dataset/internal/router"
	"fifa-dataset/pkg/usecase"
)

const (
	postgresDSN = "host=localhost user=fifa password=fifa dbname=fifa port=5432 sslmode=disable"
	redisAddr   = "localhost:6379"
	apiAddr     = ":8080"
	lokiPushURL = "http://localhost:3100/loki/api/v1/push"

	readHeaderTimeout = 5 * time.Second
	shutdownTimeout   = 10 * time.Second
)

func main() {
	logger := internallog.New("api", lokiPushURL)

	// The API only reads Postgres; the Redis client is created lazily, so it
	// never dials, and is closed right away.
	repository, redisClient, err := bootstrap.NewDependencies(postgresDSN, redisAddr)
	if err != nil {
		internallog.Fatal(logger, "initialize dependencies", err)
	}

	_ = redisClient.Close()

	responder := handler.NewResponder(logger)

	api := router.New(logger, router.Routes{
		Competitions: competition.NewHandler(responder,
			usecase.NewListCompetitions(repository),
			usecase.NewListSeasons(repository),
		).Routes(),
		Seasons: season.NewHandler(responder,
			usecase.NewGetSeasonOverview(repository),
			usecase.NewListTopScorers(repository),
			usecase.NewGetGroupStandings(repository),
			usecase.NewGetKnockoutBracket(repository),
			usecase.NewListMatches(repository),
			usecase.NewListTeams(repository),
			usecase.NewListStadiums(repository),
		).Routes(),
		Matches: match.NewHandler(responder,
			usecase.NewGetMatch(repository),
			usecase.NewGetMatchDetails(repository),
			usecase.NewGetMatchTimeline(repository),
		).Routes(),
		Teams: team.NewHandler(responder,
			usecase.NewGetTeam(repository),
			usecase.NewGetSquad(repository),
			usecase.NewGetHeadToHead(repository),
		).Routes(),
	})

	server := &http.Server{
		Addr:              apiAddr,
		Handler:           api,
		ReadHeaderTimeout: readHeaderTimeout,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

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
