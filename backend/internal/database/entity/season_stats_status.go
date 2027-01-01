package entity

import (
	"database/sql"

	"almanaque/pkg/job"
)

type (
	// SeasonStatsStatus is the row of a season with the source of its stored
	// statistics and, LEFT JOINed, its last season_stats run.
	SeasonStatsStatus struct {
		SeasonID           uint           `db:"season_id"`
		SeasonName         string         `db:"season_name"`
		CompetitionID      uint           `db:"competition_id"`
		CompetitionName    string         `db:"competition_name"`
		StartDate          sql.NullTime   `db:"start_date"`
		StatsSource        sql.NullString `db:"stats_source"`
		StatsMatchesPlayed uint           `db:"stats_matches_played"`
		PlayedMatches      uint           `db:"played_matches"`
		ScorersFIFA        uint           `db:"scorers_fifa"`
		ScorersDerived     uint           `db:"scorers_derived"`
		LastRunID          sql.NullInt64  `db:"last_run_id"`
		LastForce          sql.NullBool   `db:"last_force"`
		LastStatus         sql.NullString `db:"last_status"`
		LastResult         []byte         `db:"last_result"`
		LastError          sql.NullString `db:"last_error"`
		LastRequestedAt    sql.NullTime   `db:"last_requested_at"`
		LastStartedAt      sql.NullTime   `db:"last_started_at"`
		LastFinishedAt     sql.NullTime   `db:"last_finished_at"`
	}
)

// ToDomain maps the row to its domain entity; LastRun is nil when the season
// never had a run.
func (s SeasonStatsStatus) ToDomain() job.SeasonStatsStatus {
	status := job.SeasonStatsStatus{
		SeasonID:           s.SeasonID,
		SeasonName:         s.SeasonName,
		CompetitionID:      s.CompetitionID,
		CompetitionName:    s.CompetitionName,
		StartDate:          s.StartDate.Time,
		StatsSource:        job.ParseStatsSource(s.StatsSource.String),
		StatsMatchesPlayed: s.StatsMatchesPlayed,
		PlayedMatches:      s.PlayedMatches,
		ScorersFIFA:        s.ScorersFIFA,
		ScorersDerived:     s.ScorersDerived,
	}

	if !s.LastRunID.Valid {
		return status
	}

	status.LastRun = &job.Run{
		RunID:       uintVal(s.LastRunID),
		JobType:     job.SeasonStatsJob,
		SeasonID:    s.SeasonID,
		Force:       s.LastForce.Bool,
		Status:      job.ParseStatus(s.LastStatus.String),
		Recompute:   recomputeOf(s.LastResult),
		Error:       s.LastError.String,
		RequestedAt: s.LastRequestedAt.Time,
		StartedAt:   s.LastStartedAt.Time,
		FinishedAt:  s.LastFinishedAt.Time,
	}

	return status
}
