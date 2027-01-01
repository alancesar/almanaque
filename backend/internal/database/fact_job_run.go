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

const (
	// uniqueViolation is PostgreSQL's SQLSTATE for a unique index violation.
	uniqueViolation = "23505"
)

// CreateSeasonStatsRun records a queued season stats run and returns it. A
// season that already has an active run (queued or running) returns an error
// wrapping apperr.ErrConflict.
func (p Postgres) CreateSeasonStatsRun(ctx context.Context, seasonID uint, force bool) (job.Run, error) {
	var row entity.JobRun

	err := p.db.GetContext(ctx, &row, `
		INSERT INTO admin_job_run (job_type, season_id, force, status, requested_at)
		VALUES ('season_stats', $1, $2, 'queued', now())
		RETURNING run_id, job_type, season_id, competition_id, force, status, result, error, requested_at, started_at, finished_at`,
		seasonID, force)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
			return job.Run{}, apperr.ErrConflict
		}

		return job.Run{}, err
	}

	return row.ToDomain(), nil
}

// StartJobRun marks a run as running and returns what it was before. A run
// already succeeded (a redelivered command) is left untouched. A run that does
// not exist returns apperr.ErrRecordNotFound.
func (p Postgres) StartJobRun(ctx context.Context, runID uint) (job.Status, error) {
	var previous string

	// The subquery reads the status the UPDATE is about to overwrite.
	err := p.db.GetContext(ctx, &previous, `
		UPDATE admin_job_run AS j SET
			status = CASE WHEN old.status = 'succeeded' THEN j.status ELSE 'running' END,
			started_at = CASE WHEN old.status = 'succeeded' THEN j.started_at ELSE now() END,
			finished_at = CASE WHEN old.status = 'succeeded' THEN j.finished_at ELSE NULL END,
			error = CASE WHEN old.status = 'succeeded' THEN j.error ELSE '' END
		FROM (SELECT run_id, status FROM admin_job_run WHERE run_id = $1 FOR UPDATE) AS old
		WHERE j.run_id = old.run_id
		RETURNING old.status`, runID)
	if errors.Is(err, sql.ErrNoRows) {
		return job.Queued, apperr.ErrRecordNotFound
	}

	if err != nil {
		return job.Queued, err
	}

	return job.ParseStatus(previous), nil
}

// FinishSeasonStatsRun marks a run as succeeded, storing what it wrote, or as
// failed with the reason failure carries when failure is not empty.
func (p Postgres) FinishSeasonStatsRun(ctx context.Context, runID uint, result job.SeasonRecompute, failure string) error {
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

// ListSeasonStatsStatus returns every season with the source of its stored
// statistics and its last season stats run, newest competition editions first.
// A season_stats row with matches_played = 0 (FIFA's placeholder for a running
// edition) reports StatsNone so the admin treats it as empty.
func (p Postgres) ListSeasonStatsStatus(ctx context.Context) ([]job.SeasonStatsStatus, error) {
	var rows []entity.SeasonStatsStatus
	if err := p.db.SelectContext(ctx, &rows, `
		SELECT
			s.season_id, s.name AS season_name, s.competition_id, c.name AS competition_name,
			s.start_date,
			CASE WHEN st.matches_played > 0 THEN st.source END AS stats_source,
			COALESCE(st.matches_played, 0) AS stats_matches_played,
			COALESCE(pm.played_matches, 0) AS played_matches,
			COUNT(sc.player_id) FILTER (WHERE sc.source = 'fifa') AS scorers_fifa,
			COUNT(sc.player_id) FILTER (WHERE sc.source = 'derived') AS scorers_derived,
			j.run_id AS last_run_id, j.force AS last_force, j.status AS last_status, j.result AS last_result,
			j.error AS last_error, j.requested_at AS last_requested_at, j.started_at AS last_started_at,
			j.finished_at AS last_finished_at
		FROM season s
		JOIN competition c ON c.competition_id = s.competition_id
		LEFT JOIN season_stats st ON st.season_id = s.season_id
		LEFT JOIN (
			SELECT season_id, COUNT(*) AS played_matches
			FROM match
			WHERE match_status = 'Played'
			GROUP BY season_id
		) pm ON pm.season_id = s.season_id
		LEFT JOIN season_top_scorer sc ON sc.season_id = s.season_id
		LEFT JOIN LATERAL (
			SELECT * FROM admin_job_run
			WHERE season_id = s.season_id AND job_type = 'season_stats'
			ORDER BY requested_at DESC, run_id DESC LIMIT 1
		) j ON true
		GROUP BY s.season_id, c.competition_id, st.season_id, pm.played_matches, j.run_id, j.force, j.status,
			j.result, j.error, j.requested_at, j.started_at, j.finished_at
		ORDER BY c.name, s.start_date DESC NULLS LAST, s.season_id DESC`); err != nil {
		return nil, err
	}

	statuses := make([]job.SeasonStatsStatus, len(rows))
	for i, row := range rows {
		statuses[i] = row.ToDomain()
	}

	return statuses, nil
}

// CreateIngestionRun records a queued ingestion run of competitionID and
// returns it. A competition that already has an active run (queued or running)
// returns apperr.ErrConflict.
func (p Postgres) CreateIngestionRun(ctx context.Context, competitionID uint) (job.Run, error) {
	var row entity.JobRun

	err := p.db.GetContext(ctx, &row, `
		INSERT INTO admin_job_run (job_type, competition_id, status, requested_at)
		VALUES ('ingestion', $1, 'queued', now())
		RETURNING run_id, job_type, season_id, competition_id, force, status, result, error, requested_at, started_at, finished_at`,
		competitionID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
			return job.Run{}, apperr.ErrConflict
		}

		return job.Run{}, err
	}

	return row.ToDomain(), nil
}

// FinishIngestionRun marks an ingestion run as failed with failure. It is how
// the worker closes a run whose Backfill could not even start the seasons; a
// run that did start them is closed by SettleIngestionRun.
func (p Postgres) FinishIngestionRun(ctx context.Context, runID uint, failure string) error {
	_, err := p.db.ExecContext(ctx, `
		UPDATE admin_job_run SET status = 'failed', error = $2, finished_at = now()
		WHERE run_id = $1`, runID, failure)

	return err
}

// SeedIngestionSteps records every step of every season of a run as pending.
// Seeding again leaves the steps already recorded as they are.
func (p Postgres) SeedIngestionSteps(ctx context.Context, runID uint, seasonIDs []uint) error {
	for _, seasonID := range seasonIDs {
		for _, step := range job.IngestionSteps() {
			if _, err := p.db.ExecContext(ctx, `
				INSERT INTO admin_job_step (run_id, season_id, step) VALUES ($1, $2, $3)
				ON CONFLICT (run_id, season_id, step) DO NOTHING`, runID, seasonID, step); err != nil {
				return err
			}
		}
	}

	return nil
}

// MarkStepRunning marks a step as running for an attempt. A step already done
// is left alone (a redelivered event).
func (p Postgres) MarkStepRunning(ctx context.Context, runID, seasonID uint, step string) error {
	_, err := p.db.ExecContext(ctx, `
		UPDATE admin_job_step SET status = 'running', started_at = COALESCE(started_at, now()), finished_at = NULL
		WHERE run_id = $1 AND season_id = $2 AND step = $3 AND status <> 'done'`, runID, seasonID, step)

	return err
}

// RecordStepError stores the error of a failed attempt of a step, which stays
// running while the worker retries it.
func (p Postgres) RecordStepError(ctx context.Context, runID, seasonID uint, step, reason string) error {
	_, err := p.db.ExecContext(ctx, `
		UPDATE admin_job_step SET error = $4
		WHERE run_id = $1 AND season_id = $2 AND step = $3 AND status <> 'done'`, runID, seasonID, step, reason)

	return err
}

// MarkStepDone marks a step as done and settles its run.
func (p Postgres) MarkStepDone(ctx context.Context, runID, seasonID uint, step string) error {
	if _, err := p.db.ExecContext(ctx, `
		UPDATE admin_job_step SET status = 'done', error = '', finished_at = now()
		WHERE run_id = $1 AND season_id = $2 AND step = $3`, runID, seasonID, step); err != nil {
		return err
	}

	return p.SettleIngestionRun(ctx, runID)
}

// MarkStepFailed marks a step as failed, once its retries are exhausted, and
// settles its run.
func (p Postgres) MarkStepFailed(ctx context.Context, runID, seasonID uint, step, reason string) error {
	if _, err := p.db.ExecContext(ctx, `
		UPDATE admin_job_step SET status = 'failed', error = $4, finished_at = now()
		WHERE run_id = $1 AND season_id = $2 AND step = $3`, runID, seasonID, step, reason); err != nil {
		return err
	}

	return p.SettleIngestionRun(ctx, runID)
}

// SettleIngestionRun closes a run whose steps have all finished: failed when
// any step failed, succeeded otherwise. A run with a step still pending or
// running is left as it is. A run that failed and whose steps all succeeded
// since (a redelivered event) becomes succeeded.
func (p Postgres) SettleIngestionRun(ctx context.Context, runID uint) error {
	_, err := p.db.ExecContext(ctx, `
		UPDATE admin_job_run SET
			status = CASE WHEN failed.any THEN 'failed' ELSE 'succeeded' END,
			error = CASE WHEN failed.any THEN 'one or more steps failed' ELSE '' END,
			finished_at = now()
		FROM (SELECT EXISTS (SELECT 1 FROM admin_job_step WHERE run_id = $1 AND status = 'failed') AS any) AS failed
		WHERE run_id = $1 AND job_type = 'ingestion' AND status IN ('running', 'failed')
			AND NOT EXISTS (SELECT 1 FROM admin_job_step WHERE run_id = $1 AND status IN ('pending', 'running'))`, runID)

	return err
}

// ListLastIngestionRuns returns the latest ingestion run of every competition
// that has one, with the progress counters of each season but not the steps.
func (p Postgres) ListLastIngestionRuns(ctx context.Context) (map[uint]job.IngestionRun, error) {
	var rows []entity.JobRun
	if err := p.db.SelectContext(ctx, &rows, `
		SELECT DISTINCT ON (competition_id)
			run_id, job_type, season_id, competition_id, force, status, result, error, requested_at, started_at, finished_at
		FROM admin_job_run
		WHERE job_type = 'ingestion'
		ORDER BY competition_id, requested_at DESC, run_id DESC`); err != nil {
		return nil, err
	}

	var counts []entity.JobStepCount
	if err := p.db.SelectContext(ctx, &counts, `
		WITH last AS (
			SELECT DISTINCT ON (competition_id) run_id FROM admin_job_run
			WHERE job_type = 'ingestion'
			ORDER BY competition_id, requested_at DESC, run_id DESC
		)
		SELECT st.run_id, st.season_id, COALESCE(s.name, '') AS season_name,
			COUNT(*) AS steps_total,
			COUNT(*) FILTER (WHERE st.status = 'done') AS steps_done,
			COUNT(*) FILTER (WHERE st.status = 'failed') AS steps_failed
		FROM admin_job_step st
		JOIN last ON last.run_id = st.run_id
		LEFT JOIN season s ON s.season_id = st.season_id
		GROUP BY st.run_id, st.season_id, s.name, s.start_date
		ORDER BY st.run_id, s.start_date DESC NULLS LAST, st.season_id DESC`); err != nil {
		return nil, err
	}

	byRun := make(map[uint][]job.SeasonIngestion, len(rows))
	for _, c := range counts {
		byRun[c.RunID] = append(byRun[c.RunID], c.ToDomain())
	}

	runs := make(map[uint]job.IngestionRun, len(rows))
	for _, row := range rows {
		run := row.ToDomain()
		runs[run.CompetitionID] = job.IngestionRun{Run: run, Seasons: byRun[run.RunID]}
	}

	return runs, nil
}

// GetLastIngestionRun returns the latest ingestion run of competitionID with
// every step of each season. A competition without a run returns
// apperr.ErrRecordNotFound.
func (p Postgres) GetLastIngestionRun(ctx context.Context, competitionID uint) (job.IngestionRun, error) {
	var row entity.JobRun

	err := p.db.GetContext(ctx, &row, `
		SELECT run_id, job_type, season_id, competition_id, force, status, result, error, requested_at, started_at, finished_at
		FROM admin_job_run
		WHERE job_type = 'ingestion' AND competition_id = $1
		ORDER BY requested_at DESC, run_id DESC LIMIT 1`, competitionID)
	if errors.Is(err, sql.ErrNoRows) {
		return job.IngestionRun{}, apperr.ErrRecordNotFound
	}

	if err != nil {
		return job.IngestionRun{}, err
	}

	var steps []entity.JobStep
	if err := p.db.SelectContext(ctx, &steps, `
		SELECT st.run_id, st.season_id, COALESCE(s.name, '') AS season_name, st.step, st.status, st.error
		FROM admin_job_step st
		LEFT JOIN season s ON s.season_id = st.season_id
		WHERE st.run_id = $1
		ORDER BY s.start_date DESC NULLS LAST, st.season_id DESC, st.started_at NULLS LAST, st.step`, row.RunID); err != nil {
		return job.IngestionRun{}, err
	}

	run := job.IngestionRun{Run: row.ToDomain()}

	index := map[uint]int{}

	for _, st := range steps {
		i, ok := index[st.SeasonID]
		if !ok {
			i = len(run.Seasons)
			index[st.SeasonID] = i
			run.Seasons = append(run.Seasons, job.SeasonIngestion{SeasonID: st.SeasonID, SeasonName: st.SeasonName})
		}

		step := st.ToDomain()
		season := &run.Seasons[i]
		season.Steps = append(season.Steps, step)
		season.StepsTotal++

		switch step.Status {
		case job.StepDone:
			season.StepsDone++
		case job.StepFailed:
			season.StepsFailed++
		case job.StepPending, job.StepRunning:
		}
	}

	return run, nil
}
