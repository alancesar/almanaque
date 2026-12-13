package main

import (
	"context"
	"errors"
	"flag"
	"os"
	"os/signal"
	"syscall"

	"fifa-dataset/internal/bootstrap"
	internallog "fifa-dataset/internal/log"
	"fifa-dataset/pkg/usecase"
)

const (
	defaultPostgresDSN = "host=localhost user=fifa password=fifa dbname=fifa port=5432 sslmode=disable"
	defaultRedisAddr   = "localhost:6379"
	defaultLokiPushURL = "http://localhost:3100/loki/api/v1/push"
)

func main() {
	os.Exit(run())
}

// run recomputes the statistics and returns the process exit code.
func run() int {
	seasonID := flag.Uint("season", 0, "season ID to recompute (default: every stored season)")
	force := flag.Bool("force", false, "recompute everything derivable, even what FIFA filled in")
	flag.Parse()

	postgresDSN := envOrDefault("POSTGRES_DSN", defaultPostgresDSN)
	logger := internallog.New("season-stats", envOrDefault("LOKI_PUSH_URL", defaultLokiPushURL))

	repository, redisClient, err := bootstrap.NewDependencies(postgresDSN, defaultRedisAddr)
	if err != nil {
		internallog.Fatal(logger, "initialize dependencies", err)
	}

	defer func() {
		_ = redisClient.Close()
	}()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	results, err := usecase.NewRecomputeSeasonStats(repository).Execute(ctx, *seasonID, *force)
	if err != nil {
		logger.Error("recompute season stats", "season_id", *seasonID, "error", err)

		if errors.Is(err, context.Canceled) {
			return 130
		}

		return 1
	}

	for _, r := range results {
		if r.StatsWritten || r.ScorersWritten > 0 || r.ChampionWritten {
			logger.Info("season stats recomputed", "season_id", r.SeasonID, "stats", r.StatsWritten,
				"scorers", r.ScorersWritten, "champion", r.ChampionWritten, "force", *force)
		}
	}

	logger.Info("season stats done", "seasons", len(results), "force", *force)

	return 0
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
