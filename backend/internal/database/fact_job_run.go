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

const (
	// uniqueViolation is PostgreSQL's SQLSTATE for a unique index violation.
	uniqueViolation = "23505"
)

// CreateSeasonStatsRun records a queued season stats run and returns it. A
// season that already has an active run (queued or running) returns an error
// wrapping football.ErrConflict.
func (p Postgres) CreateSeasonStatsRun(ctx context.Context, seasonID uint, force bool) (football.JobRun, error) {
	var row entity.JobRun

	err := p.db.GetContext(ctx, &row, `
		INSERT INTO admin_job_run (job_type, season_id, force, status, requested_at)
		VALUES ('season_stats', $1, $2, 'queued', now())
		RETURNING run_id, job_type, season_id, force, status, result, error, requested_at, started_at, finished_at`,
		seasonID, force)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
			return football.JobRun{}, football.ErrConflict
		}

		return football.JobRun{}, err
	}

	return row.ToDomain(), nil
}

// StartJobRun marks a run as running and returns what it was before. A run
// already succeeded (a redelivered command) is left untouched. A run that does
// not exist returns football.ErrRecordNotFound.
func (p Postgres) StartJobRun(ctx context.Context, runID uint) (football.JobStatus, error) {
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
		return football.JobQueued, football.ErrRecordNotFound
	}

	if err != nil {
		return football.JobQueued, err
	}

	return football.ParseJobStatus(previous), nil
}

// FinishSeasonStatsRun marks a run as succeeded, storing what it wrote, or as
// failed with the reason failure carries when failure is not empty.
func (p Postgres) FinishSeasonStatsRun(ctx context.Context, runID uint, result football.SeasonRecompute, failure string) error {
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
func (p Postgres) ListSeasonStatsStatus(ctx context.Context) ([]football.SeasonStatsStatus, error) {
	var rows []entity.SeasonStatsStatus
	if err := p.db.SelectContext(ctx, &rows, `
		SELECT
			s.season_id, s.name AS season_name, s.competition_id, c.name AS competition_name,
			s.start_date,
			st.source AS stats_source,
			COUNT(sc.player_id) FILTER (WHERE sc.source = 'fifa') AS scorers_fifa,
			COUNT(sc.player_id) FILTER (WHERE sc.source = 'derived') AS scorers_derived,
			j.run_id AS last_run_id, j.force AS last_force, j.status AS last_status, j.result AS last_result,
			j.error AS last_error, j.requested_at AS last_requested_at, j.started_at AS last_started_at,
			j.finished_at AS last_finished_at
		FROM season s
		JOIN competition c ON c.competition_id = s.competition_id
		LEFT JOIN season_stats st ON st.season_id = s.season_id
		LEFT JOIN season_top_scorer sc ON sc.season_id = s.season_id
		LEFT JOIN LATERAL (
			SELECT * FROM admin_job_run
			WHERE season_id = s.season_id AND job_type = 'season_stats'
			ORDER BY requested_at DESC, run_id DESC LIMIT 1
		) j ON true
		GROUP BY s.season_id, c.competition_id, st.season_id, j.run_id, j.force, j.status, j.result, j.error,
			j.requested_at, j.started_at, j.finished_at
		ORDER BY c.name, s.start_date DESC NULLS LAST, s.season_id DESC`); err != nil {
		return nil, err
	}

	statuses := make([]football.SeasonStatsStatus, len(rows))
	for i, row := range rows {
		statuses[i] = row.ToDomain()
	}

	return statuses, nil
}
