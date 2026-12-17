package database

import (
	"context"
	"database/sql"
	"errors"

	"almanaque/internal/database/entity"
	"almanaque/pkg/apperr"
	"almanaque/pkg/featureflag"
)

// ListFeatureFlags returns every feature flag by name.
func (p Postgres) ListFeatureFlags(ctx context.Context) ([]featureflag.FeatureFlag, error) {
	var rows []entity.FeatureFlag
	if err := p.db.SelectContext(ctx, &rows, `SELECT * FROM feature_flag ORDER BY name`); err != nil {
		return nil, err
	}

	flags := make([]featureflag.FeatureFlag, len(rows))
	for i, row := range rows {
		flags[i] = row.ToDomain()
	}

	return flags, nil
}

// SetFeatureFlag turns the named flag on or off and returns it. A flag that
// does not exist returns apperr.ErrRecordNotFound.
func (p Postgres) SetFeatureFlag(ctx context.Context, name string, enabled bool) (featureflag.FeatureFlag, error) {
	var row entity.FeatureFlag

	err := p.db.GetContext(ctx, &row, `
		UPDATE feature_flag SET enabled = $2, updated_at = now()
		WHERE name = $1
		RETURNING name, enabled, created_at, updated_at`, name, enabled)
	if errors.Is(err, sql.ErrNoRows) {
		return featureflag.FeatureFlag{}, apperr.ErrRecordNotFound
	}

	if err != nil {
		return featureflag.FeatureFlag{}, err
	}

	return row.ToDomain(), nil
}
