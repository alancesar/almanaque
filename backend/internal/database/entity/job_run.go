package entity

import (
	"database/sql"
	"encoding/json"
	"time"

	"almanaque/pkg/job"
)

type (
	// JobRun is the database row of the admin job run history.
	JobRun struct {
		RunID         uint          `db:"run_id"`
		JobType       string        `db:"job_type"`
		SeasonID      sql.NullInt64 `db:"season_id"`
		CompetitionID sql.NullInt64 `db:"competition_id"`
		Force         bool          `db:"force"`
		Status        string        `db:"status"`
		Result        []byte        `db:"result"`
		Error         string        `db:"error"`
		RequestedAt   time.Time     `db:"requested_at"`
		StartedAt     sql.NullTime  `db:"started_at"`
		FinishedAt    sql.NullTime  `db:"finished_at"`
	}
)

// ToDomain maps the database row back to its domain entity. A result that is
// absent or does not parse comes back nil; its shape depends on the job type.
func (j JobRun) ToDomain() job.Run {
	run := job.Run{
		RunID:         j.RunID,
		JobType:       job.ParseType(j.JobType),
		SeasonID:      uintVal(j.SeasonID),
		CompetitionID: uintVal(j.CompetitionID),
		Force:         j.Force,
		Status:        job.ParseStatus(j.Status),
		Error:         j.Error,
		RequestedAt:   j.RequestedAt,
		StartedAt:     j.StartedAt.Time,
		FinishedAt:    j.FinishedAt.Time,
	}

	switch run.JobType {
	case job.StadiumPhotosJob:
		run.StadiumPhotos = stadiumPhotosResultOf(j.Result)
	case job.PlayerPhotosJob:
		run.PlayerPhotos = playerPhotosResultOf(j.Result)
	case job.TeamRankingsJob:
		run.TeamRankings = teamRankingsResultOf(j.Result)
	case job.BroadcastsJob:
		run.Broadcasts = broadcastsResultOf(j.Result)
	case job.SeasonStatsJob, job.IngestionJob:
		run.Recompute = recomputeOf(j.Result)
	}

	return run
}

func broadcastsResultOf(raw []byte) *job.BroadcastsResult {
	if len(raw) == 0 {
		return nil
	}

	var result job.BroadcastsResult
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil
	}

	return &result
}

func teamRankingsResultOf(raw []byte) *job.TeamRankingsResult {
	if len(raw) == 0 {
		return nil
	}

	var result job.TeamRankingsResult
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil
	}

	return &result
}

func stadiumPhotosResultOf(raw []byte) *job.StadiumPhotosResult {
	if len(raw) == 0 {
		return nil
	}

	var result job.StadiumPhotosResult
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil
	}

	return &result
}

func playerPhotosResultOf(raw []byte) *job.PlayerPhotosResult {
	if len(raw) == 0 {
		return nil
	}

	var result job.PlayerPhotosResult
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil
	}

	return &result
}

func recomputeOf(raw []byte) *job.SeasonRecompute {
	if len(raw) == 0 {
		return nil
	}

	var result job.SeasonRecompute
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil
	}

	return &result
}
