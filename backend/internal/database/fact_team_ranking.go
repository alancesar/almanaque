package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"fifa-dataset/internal/database/entity"
	"fifa-dataset/pkg/football"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jmoiron/sqlx"
)

// SaveTeamRankings stores the rankings in a single transaction; a team already
// ranked in the same publication is updated.
func (p Postgres) SaveTeamRankings(ctx context.Context, rankings []football.TeamRanking) error {
	if len(rankings) == 0 {
		return nil
	}

	type key struct {
		team uint
		date int64
	}

	rows := dedupeByKey(rankings, func(r football.TeamRanking) key {
		return key{r.TeamID, r.PublishedAt.UnixNano()}
	}, entity.NewTeamRanking)

	return p.withTx(ctx, func(tx *sqlx.Tx) error {
		return execBatch(ctx, tx, `
			INSERT INTO team_ranking (
				team_id, published_at, country_code, gender, rank, points, rated_matches, created_at, updated_at
			) VALUES (
				:team_id, :published_at, :country_code, :gender, :rank, :points, :rated_matches,
				CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
			)
			ON CONFLICT (team_id, published_at) DO UPDATE SET
				country_code = EXCLUDED.country_code, gender = EXCLUDED.gender, rank = EXCLUDED.rank,
				points = EXCLUDED.points, rated_matches = EXCLUDED.rated_matches, updated_at = CURRENT_TIMESTAMP`, rows)
	})
}

// ListGenderRankings returns, for each gender with a stored ranking, its latest
// publication and how many teams it ranks.
func (p Postgres) ListGenderRankings(ctx context.Context) ([]football.GenderRanking, error) {
	var rows []entity.GenderRanking
	if err := p.db.SelectContext(ctx, &rows, `
		SELECT gender, published_at, COUNT(*) AS teams
		FROM team_ranking r
		WHERE published_at = (SELECT MAX(published_at) FROM team_ranking WHERE gender = r.gender)
		GROUP BY gender, published_at
		ORDER BY gender`); err != nil {
		return nil, err
	}

	genders := make([]football.GenderRanking, len(rows))
	for i, row := range rows {
		genders[i] = row.ToDomain()
	}

	return genders, nil
}

// ListUpcomingMatchRankings returns the matches of seasonID still to be played
// with both sides decided, in kickoff order, with the latest ranking points of
// each side. A match whose side has no stored ranking is left out.
func (p Postgres) ListUpcomingMatchRankings(ctx context.Context, seasonID uint) ([]football.MatchProbability, error) {
	var rows []entity.MatchRanking
	if err := p.db.SelectContext(ctx, &rows, `
		SELECT m.match_id, m.home_team_id, m.away_team_id,
			hr.points AS home_points, ar.points AS away_points,
			LEAST(hr.published_at, ar.published_at) AS published_at
		FROM match m
		JOIN LATERAL (
			SELECT points, published_at FROM team_ranking
			WHERE team_id = m.home_team_id ORDER BY published_at DESC LIMIT 1
		) hr ON true
		JOIN LATERAL (
			SELECT points, published_at FROM team_ranking
			WHERE team_id = m.away_team_id ORDER BY published_at DESC LIMIT 1
		) ar ON true
		WHERE m.season_id = $1 AND m.match_status = $2
			AND m.home_team_id IS NOT NULL AND m.away_team_id IS NOT NULL
		ORDER BY m.date, m.match_id`,
		seasonID, football.MatchStatusToBePlayed.String()); err != nil {
		return nil, err
	}

	matches := make([]football.MatchProbability, len(rows))
	for i, row := range rows {
		matches[i] = row.ToDomain()
	}

	return matches, nil
}

// CreateTeamRankingsRun records a queued team rankings refresh and returns it.
// While any refresh is active (queued or running) the result is an error
// wrapping football.ErrConflict.
func (p Postgres) CreateTeamRankingsRun(ctx context.Context) (football.JobRun, error) {
	var row entity.JobRun

	err := p.db.GetContext(ctx, &row, `
		INSERT INTO admin_job_run (job_type, status, requested_at)
		VALUES ('team_rankings', 'queued', now())
		RETURNING run_id, job_type, season_id, competition_id, force, status, result, error, requested_at, started_at, finished_at`)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
			return football.JobRun{}, football.ErrConflict
		}

		return football.JobRun{}, err
	}

	return row.ToDomain(), nil
}

// FinishTeamRankingsRun marks a run as succeeded, storing what it did, or as
// failed with the reason failure carries when failure is not empty.
func (p Postgres) FinishTeamRankingsRun(ctx context.Context, runID uint, result football.TeamRankingsResult, failure string) error {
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

// GetLastTeamRankingsRun returns the latest team rankings run. No run returns
// football.ErrRecordNotFound.
func (p Postgres) GetLastTeamRankingsRun(ctx context.Context) (football.JobRun, error) {
	var row entity.JobRun

	err := p.db.GetContext(ctx, &row, `
		SELECT run_id, job_type, season_id, competition_id, force, status, result, error, requested_at, started_at, finished_at
		FROM admin_job_run
		WHERE job_type = 'team_rankings'
		ORDER BY requested_at DESC, run_id DESC LIMIT 1`)
	if errors.Is(err, sql.ErrNoRows) {
		return football.JobRun{}, football.ErrRecordNotFound
	}

	if err != nil {
		return football.JobRun{}, err
	}

	return row.ToDomain(), nil
}
