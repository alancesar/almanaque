package bootstrap

import (
	"fifa-dataset/internal/database"

	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func NewDependencies(dsn, redisAddr string) (*database.Gorm, *redis.Client, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
		// SQLite (used in tests) never enforced these; Postgres does, and GORM
		// infers some FK constraints in the wrong direction from reverse
		// "belongs to" struct fields (e.g. Confederation.Country), which
		// breaks table creation order.
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	if err != nil {
		return nil, nil, err
	}

	repository, err := database.NewGorm(db)
	if err != nil {
		return nil, nil, err
	}

	redisClient := redis.NewClient(&redis.Options{Addr: redisAddr})

	return repository, redisClient, nil
}
