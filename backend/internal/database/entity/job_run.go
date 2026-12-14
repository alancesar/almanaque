package entity

import (
	"database/sql"
	"encoding/json"
	"time"

	"almanaque/pkg/football"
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
func (j JobRun) ToDomain() football.JobRun {
	run := football.JobRun{
		RunID:         j.RunID,
		JobType:       football.ParseJobType(j.JobType),
		SeasonID:      uintVal(j.SeasonID),
		CompetitionID: uintVal(j.CompetitionID),
		Force:         j.Force,
		Status:        football.ParseJobStatus(j.Status),
		Error:         j.Error,
		RequestedAt:   j.RequestedAt,
		StartedAt:     j.StartedAt.Time,
		FinishedAt:    j.FinishedAt.Time,
	}

	switch run.JobType {
	case football.StadiumPhotosJob:
		run.StadiumPhotos = stadiumPhotosResultOf(j.Result)
	case football.TeamRankingsJob:
		run.TeamRankings = teamRankingsResultOf(j.Result)
	case football.BroadcastsJob:
		run.Broadcasts = broadcastsResultOf(j.Result)
	case football.SeasonStatsJob, football.IngestionJob:
		run.Recompute = recomputeOf(j.Result)
	}

	return run
}

func broadcastsResultOf(raw []byte) *football.BroadcastsResult {
	if len(raw) == 0 {
		return nil
	}

	var result football.BroadcastsResult
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil
	}

	return &result
}

func teamRankingsResultOf(raw []byte) *football.TeamRankingsResult {
	if len(raw) == 0 {
		return nil
	}

	var result football.TeamRankingsResult
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil
	}

	return &result
}

func stadiumPhotosResultOf(raw []byte) *football.StadiumPhotosResult {
	if len(raw) == 0 {
		return nil
	}

	var result football.StadiumPhotosResult
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil
	}

	return &result
}

func recomputeOf(raw []byte) *football.SeasonRecompute {
	if len(raw) == 0 {
		return nil
	}

	var result football.SeasonRecompute
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil
	}

	return &result
}
