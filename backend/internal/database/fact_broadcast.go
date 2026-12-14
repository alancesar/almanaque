package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"

	"almanaque/internal/database/entity"
	"almanaque/pkg/football"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jmoiron/sqlx"
)

// ListBroadcastCountries returns the countries whose broadcasts are fetched,
// by code. When seasonID is not zero each carries how many matches of that
// season and channels it has stored.
func (p Postgres) ListBroadcastCountries(ctx context.Context, seasonID uint) ([]football.BroadcastCountry, error) {
	var rows []entity.BroadcastCountry
	if err := p.db.SelectContext(ctx, &rows, `
		SELECT bc.country_code, bc.created_at,
			COUNT(DISTINCT mb.match_id) AS matches, COUNT(mb.channel_id) AS channels
		FROM broadcast_country bc
		LEFT JOIN (
			SELECT b.match_id, b.country_code, b.channel_id
			FROM match_broadcast b JOIN match m ON m.match_id = b.match_id
			WHERE m.season_id = $1
		) mb ON mb.country_code = bc.country_code
		GROUP BY bc.country_code, bc.created_at
		ORDER BY bc.country_code`, seasonID); err != nil {
		return nil, err
	}

	countries := make([]football.BroadcastCountry, len(rows))
	for i, row := range rows {
		countries[i] = row.ToDomain()
	}

	return countries, nil
}

// AddBroadcastCountry adds a country to the list; one already there is left
// alone.
func (p Postgres) AddBroadcastCountry(ctx context.Context, countryCode string) error {
	_, err := p.db.ExecContext(ctx, `
		INSERT INTO broadcast_country (country_code) VALUES ($1) ON CONFLICT (country_code) DO NOTHING`, countryCode)

	return err
}

// RemoveBroadcastCountry takes a country off the list; its stored broadcasts
// stay. A country that is not on the list returns football.ErrRecordNotFound.
func (p Postgres) RemoveBroadcastCountry(ctx context.Context, countryCode string) error {
	result, err := p.db.ExecContext(ctx, `DELETE FROM broadcast_country WHERE country_code = $1`, countryCode)
	if err != nil {
		return err
	}

	if n, err := result.RowsAffected(); err == nil && n == 0 {
		return football.ErrRecordNotFound
	}

	return nil
}

// SaveSeasonBroadcasts replaces, in a single transaction, what is stored of
// countryCode's broadcasts for the matches of seasonID. An empty list clears
// them (FIFA withdrew the schedule); other countries are not touched.
// Broadcasts of matches that are not stored (or of another season) are dropped.
func (p Postgres) SaveSeasonBroadcasts(ctx context.Context, seasonID uint, countryCode string, broadcasts []football.Broadcast) error {
	type broadcastKey struct {
		matchID   uint
		channelID uint
	}

	rows := dedupeByKey(broadcasts, func(b football.Broadcast) broadcastKey {
		return broadcastKey{matchID: b.MatchID, channelID: b.ChannelID}
	}, func(b football.Broadcast) entity.MatchBroadcast {
		b.CountryCode = countryCode
		return entity.NewMatchBroadcast(b)
	})

	return p.withTx(ctx, func(tx *sqlx.Tx) error {
		if _, err := tx.ExecContext(ctx, `
			DELETE FROM match_broadcast
			WHERE country_code = $2 AND match_id IN (SELECT match_id FROM match WHERE season_id = $1)`,
			seasonID, countryCode); err != nil {
			return err
		}

		if len(rows) == 0 {
			return nil
		}

		// A listing can run ahead of the stored schedule: keep it from breaking
		// the foreign key.
		var stored []uint
		if err := tx.SelectContext(ctx, &stored, `SELECT match_id FROM match WHERE season_id = $1`, seasonID); err != nil {
			return err
		}

		known := make(map[uint]bool, len(stored))
		for _, id := range stored {
			known[id] = true
		}

		rows = slices.DeleteFunc(rows, func(r entity.MatchBroadcast) bool { return !known[r.MatchID] })

		return execBatch(ctx, tx, `
			INSERT INTO match_broadcast (match_id, country_code, channel_id, name, logo_url, url, created_at, updated_at)
			VALUES (:match_id, :country_code, :channel_id, :name, :logo_url, :url, now(), now())`, rows)
	})
}

// ListMatchBroadcasts returns the channels that show matchID in countryCode,
// by name. A match with none returns an empty slice.
func (p Postgres) ListMatchBroadcasts(ctx context.Context, matchID uint, countryCode string) ([]football.Broadcast, error) {
	var rows []entity.MatchBroadcast
	if err := p.db.SelectContext(ctx, &rows, `
		SELECT * FROM match_broadcast WHERE match_id = $1 AND country_code = $2 ORDER BY name, channel_id`,
		matchID, countryCode); err != nil {
		return nil, err
	}

	broadcasts := make([]football.Broadcast, len(rows))
	for i, row := range rows {
		broadcasts[i] = row.ToDomain()
	}

	return broadcasts, nil
}

// HasBroadcastCountry reports whether countryCode is on the list.
func (p Postgres) HasBroadcastCountry(ctx context.Context, countryCode string) (bool, error) {
	var exists bool

	err := p.db.GetContext(ctx, &exists, `SELECT EXISTS (SELECT 1 FROM broadcast_country WHERE country_code = $1)`, countryCode)

	return exists, err
}

// CreateBroadcastsRun records a queued broadcasts refresh run for seasonID and
// returns it. While one is active (queued or running) for the season the result
// is an error wrapping football.ErrConflict.
func (p Postgres) CreateBroadcastsRun(ctx context.Context, seasonID uint) (football.JobRun, error) {
	var row entity.JobRun

	err := p.db.GetContext(ctx, &row, `
		INSERT INTO admin_job_run (job_type, season_id, status, requested_at)
		VALUES ('broadcasts', $1, 'queued', now())
		RETURNING run_id, job_type, season_id, competition_id, force, status, result, error, requested_at, started_at, finished_at`,
		seasonID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
			return football.JobRun{}, football.ErrConflict
		}

		return football.JobRun{}, err
	}

	return row.ToDomain(), nil
}

// FinishBroadcastsRun marks a run as succeeded, storing what it did, or as
// failed with the reason failure carries when failure is not empty.
func (p Postgres) FinishBroadcastsRun(ctx context.Context, runID uint, result football.BroadcastsResult, failure string) error {
	status := "succeeded"

	var payload []byte

	if failure != "" {
		status = "failed"
	} else {
		var err error

		if payload, err = json.Marshal(result); err != nil {
			return err
		}
	}

	_, err := p.db.ExecContext(ctx, `
		UPDATE admin_job_run SET status = $2, result = $3, error = $4, finished_at = now()
		WHERE run_id = $1`, runID, status, payload, failure)

	return err
}

// GetLastBroadcastsRun returns the latest broadcasts run of seasonID. A season
// without one returns football.ErrRecordNotFound.
func (p Postgres) GetLastBroadcastsRun(ctx context.Context, seasonID uint) (football.JobRun, error) {
	var row entity.JobRun

	err := p.db.GetContext(ctx, &row, `
		SELECT run_id, job_type, season_id, competition_id, force, status, result, error, requested_at, started_at, finished_at
		FROM admin_job_run
		WHERE job_type = 'broadcasts' AND season_id = $1
		ORDER BY requested_at DESC, run_id DESC LIMIT 1`, seasonID)
	if errors.Is(err, sql.ErrNoRows) {
		return football.JobRun{}, football.ErrRecordNotFound
	}

	if err != nil {
		return football.JobRun{}, err
	}

	return row.ToDomain(), nil
}
