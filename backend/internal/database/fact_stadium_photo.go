package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"almanaque/internal/database/entity"
	"almanaque/pkg/apperr"
	"almanaque/pkg/job"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jmoiron/sqlx"
)

// ListSeasonStadiumPhotos returns the stadiums of seasonID's matches with their
// source photo URL and last download attempt, by name. Whether the file is
// stored is not known here: it lives on disk.
func (p Postgres) ListSeasonStadiumPhotos(ctx context.Context, seasonID uint) ([]job.StadiumPhoto, error) {
	return p.listStadiumPhotos(ctx, `WHERE st.stadium_id IN (SELECT m.stadium_id FROM match m WHERE m.season_id = $1)`, seasonID)
}

// ListStadiumPhotos returns every stored stadium, like ListSeasonStadiumPhotos does
// for a season's.
func (p Postgres) ListStadiumPhotos(ctx context.Context) ([]job.StadiumPhoto, error) {
	return p.listStadiumPhotos(ctx, "")
}

// HasStadiumPhoto reports whether the stadium's photo was downloaded. Whether the
// file is still stored is not known here: it lives on disk.
func (p Postgres) HasStadiumPhoto(ctx context.Context, stadiumID uint) (bool, error) {
	var has bool

	err := p.db.GetContext(ctx, &has, `
		SELECT EXISTS (SELECT 1 FROM stadium_photo sp JOIN stadium_metadata sm USING (stadium_id)
			WHERE sp.stadium_id = $1 AND sp.photo_updated_at IS NOT NULL AND sm.photo_url IS NOT NULL)`, stadiumID)

	return has, err
}

// SaveStadiumMetadata stores the stadiums, all or none, replacing what each one had.
// The others are left untouched. A photo whose URL changed has to be downloaded
// again, so what is recorded of the one before is dropped.
func (p Postgres) SaveStadiumMetadata(ctx context.Context, stadiums []job.StadiumMetadata) error {
	rows := make([]entity.StadiumMetadataRow, len(stadiums))
	for i, stadium := range stadiums {
		rows[i] = entity.NewStadiumMetadataRow(stadium)
	}

	return p.withTx(ctx, func(tx *sqlx.Tx) error {
		if _, err := tx.ExecContext(ctx, `CREATE TEMP TABLE stadium_metadata_new (LIKE stadium_metadata) ON COMMIT DROP`); err != nil {
			return err
		}

		if err := execBatch(ctx, tx, `
			INSERT INTO stadium_metadata_new (stadium_id, capacity, opened_year, latitude, longitude,
				photo_url, photo_source_url, photo_author, photo_license, photo_license_url)
			VALUES (:stadium_id, :capacity, :opened_year, :latitude, :longitude,
				:photo_url, :photo_source_url, :photo_author, :photo_license, :photo_license_url)`, rows); err != nil {
			return err
		}

		if _, err := tx.ExecContext(ctx, `
			DELETE FROM stadium_photo sp USING stadium_metadata_new n
			WHERE sp.stadium_id = n.stadium_id AND n.photo_url IS DISTINCT FROM
				(SELECT sm.photo_url FROM stadium_metadata sm WHERE sm.stadium_id = n.stadium_id)`); err != nil {
			return err
		}

		_, err := tx.ExecContext(ctx, `
			INSERT INTO stadium_metadata (stadium_id, capacity, opened_year, latitude, longitude,
				photo_url, photo_source_url, photo_author, photo_license, photo_license_url)
			SELECT stadium_id, capacity, opened_year, latitude, longitude,
				photo_url, photo_source_url, photo_author, photo_license, photo_license_url
			FROM stadium_metadata_new
			ON CONFLICT (stadium_id) DO UPDATE SET
				capacity = EXCLUDED.capacity,
				opened_year = EXCLUDED.opened_year,
				latitude = EXCLUDED.latitude,
				longitude = EXCLUDED.longitude,
				photo_url = EXCLUDED.photo_url,
				photo_source_url = EXCLUDED.photo_source_url,
				photo_author = EXCLUDED.photo_author,
				photo_license = EXCLUDED.photo_license,
				photo_license_url = EXCLUDED.photo_license_url`)

		return err
	})
}

// RecordStadiumPhotoAttempt stores the outcome of a download attempt: stored
// when failure is empty, failed with failure as the reason otherwise.
func (p Postgres) RecordStadiumPhotoAttempt(ctx context.Context, stadiumID uint, failure string) error {
	status := "stored"
	if failure != "" {
		status = "failed"
	}

	_, err := p.db.ExecContext(ctx, `
		INSERT INTO stadium_photo (stadium_id, status, last_error, attempts, last_attempt_at, photo_updated_at)
		VALUES ($1, $2, $3, 1, now(), CASE WHEN $2 = 'stored' THEN now() END)
		ON CONFLICT (stadium_id) DO UPDATE SET
			status = EXCLUDED.status,
			last_error = EXCLUDED.last_error,
			attempts = stadium_photo.attempts + 1,
			last_attempt_at = now(),
			photo_updated_at = CASE WHEN EXCLUDED.status = 'stored' THEN now() ELSE stadium_photo.photo_updated_at END`,
		stadiumID, status, failure)

	return err
}

// CreateStadiumPhotosRun records a queued stadium photos run for seasonID, or for
// every stadium when it is zero, and returns it. While any stadium photos run is active (queued or running) the
// result is an error wrapping apperr.ErrConflict: the photo source's rate
// limit is global, so runs never overlap.
func (p Postgres) CreateStadiumPhotosRun(ctx context.Context, seasonID uint) (job.Run, error) {
	var row entity.JobRun

	err := p.db.GetContext(ctx, &row, `
		INSERT INTO admin_job_run (job_type, season_id, status, requested_at)
		VALUES ('stadium_photos', NULLIF($1, 0), 'queued', now())
		RETURNING run_id, job_type, season_id, competition_id, force, status, result, error, requested_at, started_at, finished_at`,
		seasonID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
			return job.Run{}, apperr.ErrConflict
		}

		return job.Run{}, err
	}

	return row.ToDomain(), nil
}

// FinishStadiumPhotosRun marks a run as succeeded, storing what it did, or as
// failed with the reason failure carries when failure is not empty.
func (p Postgres) FinishStadiumPhotosRun(ctx context.Context, runID uint, result job.StadiumPhotosResult, failure string) error {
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

// GetLastStadiumPhotosRun returns the latest stadium photos run of seasonID or of
// every stadium. A
// season without one returns apperr.ErrRecordNotFound.
func (p Postgres) GetLastStadiumPhotosRun(ctx context.Context, seasonID uint) (job.Run, error) {
	var row entity.JobRun

	err := p.db.GetContext(ctx, &row, `
		SELECT run_id, job_type, season_id, competition_id, force, status, result, error, requested_at, started_at, finished_at
		FROM admin_job_run
		WHERE job_type = 'stadium_photos' AND (season_id = $1 OR season_id IS NULL)
		ORDER BY requested_at DESC, run_id DESC LIMIT 1`, seasonID)
	if errors.Is(err, sql.ErrNoRows) {
		return job.Run{}, apperr.ErrRecordNotFound
	}

	if err != nil {
		return job.Run{}, err
	}

	return row.ToDomain(), nil
}

func (p Postgres) listStadiumPhotos(ctx context.Context, where string, args ...any) ([]job.StadiumPhoto, error) {
	var rows []entity.StadiumPhoto
	if err := p.db.SelectContext(ctx, &rows, `
		SELECT st.stadium_id, st.name, md.photo_url, sp.status, sp.last_error, sp.attempts, sp.last_attempt_at, sp.photo_updated_at
		FROM stadium st
		LEFT JOIN stadium_metadata md ON md.stadium_id = st.stadium_id
		LEFT JOIN stadium_photo sp ON sp.stadium_id = st.stadium_id
		`+where+`
		ORDER BY st.name, st.stadium_id`, args...); err != nil {
		return nil, err
	}

	photos := make([]job.StadiumPhoto, len(rows))
	for i, row := range rows {
		photos[i] = row.ToDomain()
	}

	return photos, nil
}
