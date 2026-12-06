package bootstrap

import (
	"database/sql"
	"errors"

	"fifa-dataset/internal/database"
	"fifa-dataset/migrations"

	"github.com/golang-migrate/migrate/v4"
	migratepostgres "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jmoiron/sqlx"
	"github.com/redis/go-redis/v9"

	// Registers the "pgx" database/sql driver used by sqlx.Connect.
	_ "github.com/jackc/pgx/v5/stdlib"
)

// NewDependencies connects to Postgres, applies pending migrations, and
// connects to Redis.
func NewDependencies(dsn, redisAddr string) (*database.Postgres, *redis.Client, error) {
	db, err := sqlx.Connect("pgx", dsn)
	if err != nil {
		return nil, nil, err
	}

	// The consumer runs six concurrent handlers plus metric collectors over
	// this one pool — cap it so they can't exhaust Postgres connections.
	db.SetMaxOpenConns(10)

	if err := MigrateUp(db.DB); err != nil {
		return nil, nil, err
	}

	repository := database.NewPostgres(db)

	redisClient := redis.NewClient(&redis.Options{Addr: redisAddr})

	return repository, redisClient, nil
}

// MigrateUp applies every pending embedded migration to db.
func MigrateUp(db *sql.DB) error {
	driver, err := migratepostgres.WithInstance(db, &migratepostgres.Config{})
	if err != nil {
		return err
	}

	source, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return err
	}

	m, err := migrate.NewWithInstance("iofs", source, "postgres", driver)
	if err != nil {
		return err
	}

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}

	return nil
}
