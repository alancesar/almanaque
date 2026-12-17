package bootstrap

import (
	"errors"
	"sync"
	"time"

	"almanaque/internal/database"

	"github.com/XSAM/otelsql"
	"github.com/jmoiron/sqlx"
	redisotelnative "github.com/redis/go-redis/extra/redisotel-native/v9"
	"github.com/redis/go-redis/extra/redisotel/v9"
	"github.com/redis/go-redis/v9"
	semconv "go.opentelemetry.io/otel/semconv/v1.45.0"

	// Registers the "pgx" database/sql driver used by sqlx.Connect.
	_ "github.com/jackc/pgx/v5/stdlib"
)

const (
	// redisMetricGroups selects the OTel Redis client metric groups: command
	// latency, basic connection pool state/creation, and resiliency errors.
	redisMetricGroups = redisotelnative.MetricGroupFlagCommand |
		redisotelnative.MetricGroupFlagConnectionBasic |
		redisotelnative.MetricGroupFlagResiliency
)

type (
	// Dependencies holds the shared infrastructure clients opened by
	// NewDependencies. Call Close on shutdown to close connections and flush
	// Redis client metrics before shutting down telemetry.
	Dependencies struct {
		Repository *database.Postgres
		Redis      *redis.Client

		db                   *sqlx.DB
		shutdownRedisMetrics func() error
		closeOnce            sync.Once
		closeErr             error
	}

	// Option customizes NewDependencies.
	Option func(*options)

	options struct {
		redisMetrics bool
	}
)

// NewDependencies connects to Postgres and Redis, both traced: every query and
// command becomes a span of the trace in its context (a no-op without a
// TracerProvider). When WithRedisMetrics(true) is passed, native Redis client
// metrics are initialized against the global MeterProvider before creating the
// Redis client.
func NewDependencies(dsn, redisAddr string, opts ...Option) (*Dependencies, error) {
	var o options
	for _, opt := range opts {
		opt(&o)
	}

	traced, err := otelsql.Open("pgx", dsn,
		otelsql.WithAttributes(semconv.DBSystemNamePostgreSQL),
		otelsql.WithSpanOptions(otelsql.SpanOptions{OmitRows: true}),
	)
	if err != nil {
		return nil, err
	}

	db := sqlx.NewDb(traced, "pgx")

	if err := db.Ping(); err != nil {
		return nil, errors.Join(err, db.Close())
	}

	// The worker runs ten concurrent handlers plus metric collectors over
	// this one pool — cap it so they can't exhaust Postgres connections.
	db.SetMaxOpenConns(20)

	repository := database.NewPostgres(db)

	shutdownRedisMetrics, err := initRedisMetrics(o.redisMetrics)
	if err != nil {
		return nil, errors.Join(err, db.Close())
	}

	// Every stream subscriber of the worker polls with a blocking XREADGROUP
	// over this one client, next to the publisher and the cache. The go-redis
	// default pool (10×GOMAXPROCS) is close to the subscriber count on a
	// small container, and an exhausted pool fails with "connection pool
	// timeout". So the size is fixed above the subscriber count instead of
	// following the CPU count. The idle and lifetime limits retire a
	// connection before the server or a proxy in between can close it
	// unnoticed.
	redisClient := redis.NewClient(&redis.Options{
		Addr:            redisAddr,
		PoolSize:        64,
		MinIdleConns:    8,
		ConnMaxIdleTime: 4 * time.Minute,
		ConnMaxLifetime: 30 * time.Minute,
		PoolTimeout:     10 * time.Second,
	})

	if err := instrumentRedisTracing(redisClient); err != nil {
		var cleanupErrs []error

		cleanupErrs = append(cleanupErrs, err, redisClient.Close())
		if shutdownRedisMetrics != nil {
			cleanupErrs = append(cleanupErrs, shutdownRedisMetrics())
		}

		cleanupErrs = append(cleanupErrs, db.Close())

		return nil, errors.Join(cleanupErrs...)
	}

	return &Dependencies{
		Repository:           repository,
		Redis:                redisClient,
		db:                   db,
		shutdownRedisMetrics: shutdownRedisMetrics,
	}, nil
}

// Close releases the Redis and Postgres connections and shuts down native
// Redis OTel metrics so buffered samples flush into the active MeterProvider
// before telemetry shuts down. Safe to call multiple times.
func (d *Dependencies) Close() error {
	if d == nil {
		return nil
	}

	d.closeOnce.Do(func() {
		var errs []error

		if d.Redis != nil {
			// watermill-redisstream's Publisher.Close closes the shared client
			// before deps.Close runs on graceful shutdown.
			if err := d.Redis.Close(); err != nil && !errors.Is(err, redis.ErrClosed) {
				errs = append(errs, err)
			}
		}

		if d.shutdownRedisMetrics != nil {
			errs = append(errs, d.shutdownRedisMetrics())
		}

		if d.db != nil {
			errs = append(errs, d.db.Close())
		}

		d.closeErr = errors.Join(errs...)
	})

	return d.closeErr
}

// WithRedisMetrics enables native OpenTelemetry Redis client metrics using the
// global MeterProvider. Pass telemetry.Telemetry.Enabled so local runs with
// telemetry disabled do not start background metric workers.
func WithRedisMetrics(enabled bool) Option {
	return func(o *options) { o.redisMetrics = enabled }
}

func initRedisMetrics(enabled bool) (func() error, error) {
	if !enabled {
		return nil, nil
	}

	instance := redisotelnative.GetObservabilityInstance()
	cfg := redisotelnative.NewConfig().
		WithEnabled(true).
		WithMetricGroups(redisMetricGroups)

	if err := instance.Init(cfg); err != nil {
		return nil, err
	}

	return instance.Shutdown, nil
}

func instrumentRedisTracing(client *redis.Client) error {
	// Omit raw command arguments so cached JSON blobs and Watermill XADD
	// payloads are not copied into trace spans.
	return redisotel.InstrumentTracing(client, redisotel.WithDBStatement(false))
}
