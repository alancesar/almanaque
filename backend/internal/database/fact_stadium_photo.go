package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"fifa-dataset/internal/database/entity"
	"fifa-dataset/pkg/football"

	"github.com/jackc/pgx/v5/pgconn"
)

// ListSeasonStadiumPhotos returns the stadiums of seasonID's matches with their
// source photo URL and last download attempt, by name. Whether the file is
// stored is not known here: it lives on disk.
func (p Postgres) ListSeasonStadiumPhotos(ctx context.Context, seasonID uint) ([]football.StadiumPhoto, error) {
	var rows []entity.StadiumPhoto
	if err := p.db.SelectContext(ctx, &rows, `
		SELECT st.stadium_id, st.name, md.photo_url, sp.status, sp.last_error, sp.attempts, sp.last_attempt_at
		FROM stadium st
		LEFT JOIN stadium_metadata md ON md.stadium_id = st.stadium_id
		LEFT JOIN stadium_photo sp ON sp.stadium_id = st.stadium_id
		WHERE st.stadium_id IN (SELECT m.stadium_id FROM match m WHERE m.season_id = $1)
		ORDER BY st.name, st.stadium_id`, seasonID); err != nil {
		return nil, err
	}

	photos := make([]football.StadiumPhoto, len(rows))
	for i, row := range rows {
		photos[i] = row.ToDomain()
	}

	return photos, nil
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

// CreateStadiumPhotosRun records a queued stadium photos run for seasonID and
// returns it. While any stadium photos run is active (queued or running) the
// result is an error wrapping football.ErrConflict: the photo source's rate
// limit is global, so runs never overlap.
func (p Postgres) CreateStadiumPhotosRun(ctx context.Context, seasonID uint) (football.JobRun, error) {
	var row entity.JobRun

	err := p.db.GetContext(ctx, &row, `
		INSERT INTO admin_job_run (job_type, season_id, status, requested_at)
		VALUES ('stadium_photos', $1, 'queued', now())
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

// FinishStadiumPhotosRun marks a run as succeeded, storing what it did, or as
// failed with the reason failure carries when failure is not empty.
func (p Postgres) FinishStadiumPhotosRun(ctx context.Context, runID uint, result football.StadiumPhotosResult, failure string) error {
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

// GetLastStadiumPhotosRun returns the latest stadium photos run of seasonID. A
// season without one returns football.ErrRecordNotFound.
func (p Postgres) GetLastStadiumPhotosRun(ctx context.Context, seasonID uint) (football.JobRun, error) {
	var row entity.JobRun

	err := p.db.GetContext(ctx, &row, `
		SELECT run_id, job_type, season_id, competition_id, force, status, result, error, requested_at, started_at, finished_at
		FROM admin_job_run
		WHERE job_type = 'stadium_photos' AND season_id = $1
		ORDER BY requested_at DESC, run_id DESC LIMIT 1`, seasonID)
	if errors.Is(err, sql.ErrNoRows) {
		return football.JobRun{}, football.ErrRecordNotFound
	}

	if err != nil {
		return football.JobRun{}, err
	}

	return row.ToDomain(), nil
}
