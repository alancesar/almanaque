package entity

import (
	"time"

	"fifa-dataset/pkg/football"
)

type (
	// FeatureFlag is the database row of a feature flag.
	FeatureFlag struct {
		Name      string    `db:"name"`
		Enabled   bool      `db:"enabled"`
		CreatedAt time.Time `db:"created_at"`
		UpdatedAt time.Time `db:"updated_at"`
	}
)

// ToDomain maps the database row back to its domain entity.
func (f FeatureFlag) ToDomain() football.FeatureFlag {
	return football.FeatureFlag{
		Name:      f.Name,
		Enabled:   f.Enabled,
		UpdatedAt: f.UpdatedAt,
	}
}
