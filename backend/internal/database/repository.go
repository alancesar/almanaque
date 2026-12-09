package database

import (
	"context"
	"database/sql"

	"github.com/jmoiron/sqlx"
)

const (
	// batchSize caps rows per multi-row INSERT so bind parameters stay well
	// below PostgreSQL's 65,535 limit even on wide tables like match (~24 cols).
	batchSize = 500
)

type (
	// Postgres is the repository backed by PostgreSQL through sqlx.
	Postgres struct {
		db *sqlx.DB
	}
)

// NewPostgres returns a repository that runs its queries on db.
func NewPostgres(db *sqlx.DB) *Postgres {
	return &Postgres{db: db}
}

// SaveFailedEvent parks an event whose handler exhausted its retries; a
// repeated eventID is ignored.
func (p Postgres) SaveFailedEvent(ctx context.Context, eventID, eventType, payload, reason string) error {
	_, err := p.db.ExecContext(ctx, `
		INSERT INTO failed_event (event_id, event_type, payload, reason, created_at)
		VALUES ($1, $2, $3, $4, now())
		ON CONFLICT (event_id) DO NOTHING`, eventID, eventType, payload, reason)

	return err
}

func (p Postgres) withTx(ctx context.Context, fn func(tx *sqlx.Tx) error) error {
	tx, err := p.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}

	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}

	return tx.Commit()
}

// nullID extracts a non-negative uint from a nullable bigint column.
func nullID(v sql.NullInt64) (uint, bool) {
	if !v.Valid || v.Int64 < 0 {
		return 0, false
	}

	return uint(v.Int64), true
}

// execBatch runs a multi-row NamedExecContext in chunks of batchSize.
func execBatch[T any](ctx context.Context, tx *sqlx.Tx, query string, rows []T) error {
	for start := 0; start < len(rows); start += batchSize {
		end := min(start+batchSize, len(rows))
		if _, err := tx.NamedExecContext(ctx, query, rows[start:end]); err != nil {
			return err
		}
	}

	return nil
}

// dedupeByKey maps items into database rows, keeping the last item per key so
// PostgreSQL ON CONFLICT DO UPDATE never sees duplicate primary keys within a
// single multi-row INSERT statement.
func dedupeByKey[In, Out any, K comparable](items []In, keyFn func(In) K, mapFn func(In) Out) []Out {
	index := make(map[K]int, len(items))
	rows := make([]Out, 0, len(items))

	for _, item := range items {
		k := keyFn(item)
		if idx, exists := index[k]; exists {
			rows[idx] = mapFn(item)
			continue
		}

		index[k] = len(rows)
		rows = append(rows, mapFn(item))
	}

	return rows
}
