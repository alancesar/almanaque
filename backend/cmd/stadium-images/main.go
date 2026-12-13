package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"slices"
	"syscall"
	"time"

	"fifa-dataset/internal/bootstrap"
	internallog "fifa-dataset/internal/log"
	"fifa-dataset/internal/stadiumphoto"
	"fifa-dataset/internal/telemetry"
)

const (
	defaultPostgresDSN = "host=localhost user=fifa password=fifa dbname=fifa port=5432 sslmode=disable"
	defaultRedisAddr   = "localhost:6379"

	// pause keeps the run under Wikimedia's rate limit; retryWait is how long
	// to wait before the one retry after a 429.
	pause     = time.Second
	retryWait = 10 * time.Second
)

func main() {
	os.Exit(run())
}

// run downloads the missing photos and returns the process exit code.
func run() int {
	postgresDSN := envOrDefault("POSTGRES_DSN", defaultPostgresDSN)
	dir := envOrDefault("STADIUM_IMAGES_DIR", stadiumphoto.DefaultDir)

	telem, telemErr := telemetry.Setup(context.Background(), "stadium-images")
	defer telem.Shutdown()

	logger := internallog.New("stadium-images", telem.LogHandler())
	internallog.OnFatal(telem.Shutdown)

	if telemErr != nil {
		logger.Warn("telemetry disabled", "error", telemErr)
	}

	repository, redisClient, err := bootstrap.NewDependencies(postgresDSN, defaultRedisAddr)
	if err != nil {
		internallog.Fatal(logger, "initialize dependencies", err)
	}

	defer func() {
		_ = redisClient.Close()
	}()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	urls, err := repository.ListStadiumPhotoURLs(ctx)
	if err != nil {
		internallog.Fatal(logger, "list stadium photos", err)
	}

	ids := make([]uint, 0, len(urls))
	for id := range urls {
		ids = append(ids, id)
	}

	slices.Sort(ids)

	client := stadiumphoto.NewClient()
	downloaded, skipped, failed := 0, 0, 0

	for _, id := range ids {
		if ctx.Err() != nil {
			break
		}

		if stadiumphoto.Exists(dir, id) {
			skipped++
			continue
		}

		if err := download(ctx, client, dir, id, urls[id]); err != nil {
			failed++

			logger.Error("download stadium photo", "stadium_id", id, "error", err)

			continue
		}

		downloaded++

		sleep(ctx, pause)
	}

	logger.Info("stadium photos done", "downloaded", downloaded, "skipped", skipped, "failed", failed, "dir", dir)

	if failed > 0 {
		return 1
	}

	return 0
}

// download fetches one photo, retrying once when the source rate-limits.
func download(ctx context.Context, client *http.Client, dir string, id uint, url string) error {
	err := stadiumphoto.Download(ctx, client, dir, id, url)
	if !errors.Is(err, stadiumphoto.ErrRateLimited) {
		return err
	}

	sleep(ctx, retryWait)

	return stadiumphoto.Download(ctx, client, dir, id, url)
}

func sleep(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
