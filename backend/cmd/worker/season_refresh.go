package main

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

// minSeasonRefreshInterval is the shortest interval accepted. A refresh asks the
// fdh-api again for every played match it has no power ranking for, one request
// every FDH_REQUEST_DELAY, so a full World Cup takes minutes: a shorter interval
// would queue refreshes faster than they are handled.
const (
	minSeasonRefreshInterval = 5 * time.Minute
)

type (
	seasonRefresher interface {
		Execute(ctx context.Context) (int, error)
	}
)

// parseSeasonRefreshInterval reads SEASON_REFRESH_INTERVAL. Empty or zero means
// off.
func parseSeasonRefreshInterval(value string) (time.Duration, error) {
	if value == "" {
		return 0, nil
	}

	interval, err := time.ParseDuration(value)
	if err != nil || (interval != 0 && interval < minSeasonRefreshInterval) {
		return 0, fmt.Errorf("%q is not zero or a duration of at least %s (e.g. 10m)", value, minSeasonRefreshInterval)
	}

	return interval, nil
}

// refreshSeasons refreshes the running seasons every interval until ctx is done.
// It returns at once when interval is zero. A refresh that fails is logged and
// the next one tries again.
func refreshSeasons(ctx context.Context, interval time.Duration, refresher seasonRefresher, logger *slog.Logger) {
	if interval <= 0 {
		return
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			count, err := refresher.Execute(ctx)
			if err != nil {
				logger.ErrorContext(ctx, "refresh running seasons", "published", count, "error", err)
				continue
			}

			logger.InfoContext(ctx, "refreshed running seasons", "published", count)
		}
	}
}
