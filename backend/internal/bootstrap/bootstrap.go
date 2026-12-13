package bootstrap

import (
	"fifa-dataset/internal/database"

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

	redisClient := redis.NewClient(&redis.Options{Addr: redisAddr})

	if err := redisotel.InstrumentTracing(redisClient); err != nil {
		_ = db.Close()
		_ = redisClient.Close()

		return nil, nil, err
	}

	return repository, redisClient, nil
}
