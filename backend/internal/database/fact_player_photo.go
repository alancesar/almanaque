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
)

// ListPlayerPhotos returns every stored player with the state of the photo from
// Wikimedia Commons, by name. Whether the file is still stored is not known here:
// it lives on disk.
func (p Postgres) ListPlayerPhotos(ctx context.Context) ([]job.PlayerPhoto, error) {
	var rows []entity.PlayerPhoto
	if err := p.db.SelectContext(ctx, &rows, `
		SELECT p.player_id, COALESCE(pm.name, p.name) AS name, pm.photo_url, pm.photo_downloaded_at, pm.photo_error
		FROM player p
		LEFT JOIN player_metadata pm ON pm.player_id = p.player_id
		ORDER BY 2, 1`); err != nil {
		return nil, err
	}

	photos := make([]job.PlayerPhoto, len(rows))
	for i, row := range rows {
		photos[i] = row.ToDomain()
	}

	return photos, nil
}

// SavePlayerPhotoSources stores the sources on the players that have a
// player_metadata row, all or none, and returns how many do. The others keep the
// photo they had. A photo whose URL changed has to be downloaded again.
func (p Postgres) SavePlayerPhotoSources(ctx context.Context, sources []job.PlayerPhotoSource) (uint, error) {
	ids := make([]int64, len(sources))
	urls := make([]string, len(sources))
	pages := make([]string, len(sources))
	authors := make([]string, len(sources))
	licenses := make([]string, len(sources))
	licenseURLs := make([]string, len(sources))

	for i, source := range sources {
		ids[i] = int64(source.PlayerID) //nolint:gosec // the usecase takes no ID over the int64 limit
		urls[i] = source.URL
		pages[i] = source.Credit.SourceURL
		authors[i] = source.Credit.Author
		licenses[i] = source.Credit.License
		licenseURLs[i] = source.Credit.LicenseURL
	}

	result, err := p.db.ExecContext(ctx, `
		UPDATE player_metadata pm SET
			photo_url = NULLIF(v.url, ''),
			photo_source_url = NULLIF(v.page, ''),
			photo_author = NULLIF(v.author, ''),
			photo_license = NULLIF(v.license, ''),
			photo_license_url = NULLIF(v.license_url, ''),
			photo_downloaded_at = CASE WHEN pm.photo_url = v.url THEN pm.photo_downloaded_at END,
			photo_error = CASE WHEN pm.photo_url = v.url THEN pm.photo_error END
		FROM unnest($1::bigint[], $2::text[], $3::text[], $4::text[], $5::text[], $6::text[])
			AS v(player_id, url, page, author, license, license_url)
		WHERE pm.player_id = v.player_id`, ids, urls, pages, authors, licenses, licenseURLs)
	if err != nil {
		return 0, err
	}

	updated, err := result.RowsAffected()

	return uint(max(updated, 0)), err
}

// RecordPlayerPhotoAttempt stores the outcome of downloading url for the player:
// stored when failure is empty, failed with failure as the reason otherwise. It
// changes nothing when url is no longer the player's photo.
func (p Postgres) RecordPlayerPhotoAttempt(ctx context.Context, playerID uint, url, failure string) error {
	_, err := p.db.ExecContext(ctx, `
		UPDATE player_metadata SET
			photo_downloaded_at = CASE WHEN $3 = '' THEN now() END,
			photo_error = NULLIF($3, '')
		WHERE player_id = $1 AND photo_url = $2`, playerID, url, failure)

	return err
}

// CreatePlayerPhotosRun records a queued player photos run and returns it. While
// one is active (queued or running) the result is an error wrapping
// apperr.ErrConflict.
func (p Postgres) CreatePlayerPhotosRun(ctx context.Context) (job.Run, error) {
	var row entity.JobRun

	err := p.db.GetContext(ctx, &row, `
		INSERT INTO admin_job_run (job_type, status, requested_at)
		VALUES ('player_photos', 'queued', now())
		RETURNING run_id, job_type, season_id, competition_id, force, status, result, error, requested_at, started_at, finished_at`)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
			return job.Run{}, apperr.ErrConflict
		}

		return job.Run{}, err
	}

	return row.ToDomain(), nil
}

// FinishPlayerPhotosRun marks a run as succeeded, storing what it did, or as
// failed with the reason failure carries when failure is not empty.
func (p Postgres) FinishPlayerPhotosRun(ctx context.Context, runID uint, result job.PlayerPhotosResult, failure string) error {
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

// GetLastPlayerPhotosRun returns the latest player photos run. No run returns
// apperr.ErrRecordNotFound.
func (p Postgres) GetLastPlayerPhotosRun(ctx context.Context) (job.Run, error) {
	var row entity.JobRun

	err := p.db.GetContext(ctx, &row, `
		SELECT run_id, job_type, season_id, competition_id, force, status, result, error, requested_at, started_at, finished_at
		FROM admin_job_run
		WHERE job_type = 'player_photos'
		ORDER BY requested_at DESC, run_id DESC LIMIT 1`)
	if errors.Is(err, sql.ErrNoRows) {
		return job.Run{}, apperr.ErrRecordNotFound
	}

	if err != nil {
		return job.Run{}, err
	}

	return row.ToDomain(), nil
}
