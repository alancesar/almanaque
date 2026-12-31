-- Player photos from Wikimedia Commons on a database created before player_metadata had the photo_* columns.
-- Run it before deploying the API that reads them: without the columns, every player page answers 500.
BEGIN;
ALTER TABLE player_metadata
    ADD COLUMN photo_url text CHECK (photo_url <> ''),
    ADD COLUMN photo_source_url text CHECK (photo_source_url <> ''),
    ADD COLUMN photo_author text CHECK (photo_author <> ''),
    ADD COLUMN photo_license text CHECK (photo_license <> ''),
    ADD COLUMN photo_license_url text CHECK (photo_license_url <> ''),
    ADD COLUMN photo_downloaded_at timestamp with time zone,
    ADD COLUMN photo_error text CHECK (photo_error <> ''),
    ADD CONSTRAINT player_metadata_photo_credit_check CHECK (
        photo_url IS NULL OR (photo_source_url IS NOT NULL AND photo_license IS NOT NULL));
ALTER TABLE admin_job_run DROP CONSTRAINT admin_job_run_job_type_check;
ALTER TABLE admin_job_run ADD CONSTRAINT admin_job_run_job_type_check CHECK (
    (job_type = 'season_stats' AND season_id IS NOT NULL)
    OR (job_type = 'ingestion' AND competition_id IS NOT NULL)
    OR (job_type = 'stadium_photos' AND season_id IS NOT NULL)
    OR (job_type = 'broadcasts' AND season_id IS NOT NULL)
    OR job_type IN ('team_rankings', 'player_photos'));
CREATE UNIQUE INDEX uq_admin_job_run_active_player_photos ON admin_job_run ((true))
    WHERE job_type = 'player_photos' AND status IN ('queued', 'running');
COMMIT;
