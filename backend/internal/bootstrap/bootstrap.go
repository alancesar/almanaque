package bootstrap

import (
	"time"

	"almanaque/internal/database"

	"github.com/XSAM/otelsql"
	"github.com/jmoiron/sqlx"
	"github.com/redis/go-redis/extra/redisotel/v9"
	"github.com/redis/go-redis/v9"
	semconv "go.opentelemetry.io/otel/semconv/v1.45.0"

	// Registers the "pgx" database/sql driver used by sqlx.Connect.
	_ "github.com/jackc/pgx/v5/stdlib"
)

// NewDependencies connects to Postgres and Redis, both traced: every query and
// command becomes a span of the trace in its context (a no-op without a
// TracerProvider).
func NewDependencies(dsn, redisAddr string) (*database.Postgres, *redis.Client, error) {
	traced, err := otelsql.Open("pgx", dsn,
		otelsql.WithAttributes(semconv.DBSystemNamePostgreSQL),
		otelsql.WithSpanOptions(otelsql.SpanOptions{OmitRows: true}),
	)
	if err != nil {
		return nil, nil, err
	}

	db := sqlx.NewDb(traced, "pgx")

	if err := db.Ping(); err != nil {
		_ = db.Close()

		return nil, nil, err
	}

	// The worker runs ten concurrent handlers plus metric collectors over
	// this one pool — cap it so they can't exhaust Postgres connections.
	db.SetMaxOpenConns(20)

	repository := database.NewPostgres(db)

	// The worker runs ~18 stream subscribers, each looping on a blocking
	// XREADGROUP, over this one client. go-redis sizes the pool at
	// 10×GOMAXPROCS, which is smaller than that on a 1-CPU container, so
	// the subscribers starve the handlers and the publisher ("connection
	// pool timeout"). Size it explicitly, keep a few warm connections, and
	// recycle idle ones before a proxy or NAT silently drops them.
	redisClient := redis.NewClient(&redis.Options{
		Addr:            redisAddr,
		PoolSize:        64,
		MinIdleConns:    8,
		ConnMaxIdleTime: 4 * time.Minute,
		ConnMaxLifetime: 30 * time.Minute,
		PoolTimeout:     10 * time.Second,
	})

	if err := redisotel.InstrumentTracing(redisClient); err != nil {
		_ = db.Close()
		_ = redisClient.Close()

		return nil, nil, err
	}

	return repository, redisClient, nil
}
