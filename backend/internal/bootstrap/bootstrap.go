package bootstrap

import (
	"fifa-dataset/internal/database"

	"github.com/jmoiron/sqlx"
	"github.com/redis/go-redis/v9"

	// Registers the "pgx" database/sql driver used by sqlx.Connect.
	_ "github.com/jackc/pgx/v5/stdlib"
)

// NewDependencies connects to Postgres and Redis.
func NewDependencies(dsn, redisAddr string) (*database.Postgres, *redis.Client, error) {
	db, err := sqlx.Connect("pgx", dsn)
	if err != nil {
		return nil, nil, err
	}

	// The consumer runs six concurrent handlers plus metric collectors over
	// this one pool — cap it so they can't exhaust Postgres connections.
	db.SetMaxOpenConns(10)

	repository := database.NewPostgres(db)

	redisClient := redis.NewClient(&redis.Options{Addr: redisAddr})

	return repository, redisClient, nil
}
