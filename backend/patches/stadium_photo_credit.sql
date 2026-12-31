-- Credit of the stadium photos on a database created before stadium_metadata had the photo_* columns.
-- Run it before deploying the API that reads them: without the columns, the stadium pages answer 500.
BEGIN;
ALTER TABLE stadium_metadata
    ADD COLUMN photo_source_url text CHECK (photo_source_url <> ''),
    ADD COLUMN photo_author text CHECK (photo_author <> ''),
    ADD COLUMN photo_license text CHECK (photo_license <> ''),
    ADD COLUMN photo_license_url text CHECK (photo_license_url <> '');
ALTER TABLE admin_job_run DROP CONSTRAINT admin_job_run_job_type_check;
ALTER TABLE admin_job_run ADD CONSTRAINT admin_job_run_job_type_check CHECK (
    (job_type = 'season_stats' AND season_id IS NOT NULL)
    OR (job_type = 'ingestion' AND competition_id IS NOT NULL)
    OR (job_type = 'broadcasts' AND season_id IS NOT NULL)
    OR job_type IN ('team_rankings', 'stadium_photos', 'player_photos'));
-- The API now shows only the photos recorded as downloaded. Files older than the record
-- count as downloaded; the ones that do not exist still read as missing.
INSERT INTO stadium_photo (stadium_id, status, photo_updated_at)
SELECT st.stadium_id, 'stored', now()
FROM stadium st JOIN stadium_metadata sm USING (stadium_id)
WHERE sm.photo_url IS NOT NULL
ON CONFLICT (stadium_id) DO UPDATE SET photo_updated_at = COALESCE(stadium_photo.photo_updated_at, now());
COMMIT;
