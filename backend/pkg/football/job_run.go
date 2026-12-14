package football

import "time"

// JobType, JobStatus and StatsSource values: the admin jobs whose runs are
// recorded, where a run is in its life, and where a season's stored statistics
// came from.
const (
	SeasonStatsJob   JobType = 0
	IngestionJob     JobType = 1
	StadiumPhotosJob JobType = 2
	TeamRankingsJob  JobType = 3
	BroadcastsJob    JobType = 4

	JobQueued    JobStatus = 0
	JobRunning   JobStatus = 1
	JobSucceeded JobStatus = 2
	JobFailed    JobStatus = 3

	StatsNone    StatsSource = 0
	StatsFIFA    StatsSource = 1
	StatsDerived StatsSource = 2
)

type (
	// JobType identifies an admin job.
	JobType uint

	// JobStatus is the state of an admin job run.
	JobStatus uint

	// StatsSource says where a season's aggregate statistics row came from.
	StatsSource uint

	// JobRun is one run of an admin job on a season or competition.
	JobRun struct {
		RunID   uint    `json:"run_id"`
		JobType JobType `json:"job_type"`
		// SeasonID is the season of a season stats run; zero for an ingestion.
		SeasonID uint `json:"season_id"`
		// CompetitionID is the competition of an ingestion run; zero for a
		// season stats run.
		CompetitionID uint      `json:"competition_id"`
		Force         bool      `json:"force"`
		Status        JobStatus `json:"status"`
		// Recompute is what a season stats run wrote; nil until it finishes.
		Recompute *SeasonRecompute `json:"recompute,omitempty"`
		// StadiumPhotos is what a stadium photos run did; nil until it finishes.
		StadiumPhotos *StadiumPhotosResult `json:"stadium_photos,omitempty"`
		// TeamRankings is what a team rankings refresh stored; nil until it finishes.
		TeamRankings *TeamRankingsResult `json:"team_rankings,omitempty"`
		// Broadcasts is what a broadcasts refresh stored; nil until it finishes.
		Broadcasts *BroadcastsResult `json:"broadcasts,omitempty"`
		// Error is why the run failed; empty otherwise.
		Error       string    `json:"error"`
		RequestedAt time.Time `json:"requested_at"`
		// StartedAt and FinishedAt are zero until the run reaches that state.
		StartedAt  time.Time `json:"started_at"`
		FinishedAt time.Time `json:"finished_at"`
	}

	// SeasonStatsStatus is the state of a season's statistics and its last
	// recompute run, as the admin lists it.
	SeasonStatsStatus struct {
		SeasonID        uint        `json:"season_id"`
		SeasonName      string      `json:"season_name"`
		CompetitionID   uint        `json:"competition_id"`
		CompetitionName string      `json:"competition_name"`
		StartDate       time.Time   `json:"start_date"`
		StatsSource     StatsSource `json:"stats_source"`
		// ScorersFIFA and ScorersDerived count the season's top scorer rows by
		// where they came from.
		ScorersFIFA    uint `json:"scorers_fifa"`
		ScorersDerived uint `json:"scorers_derived"`
		// LastRun is nil when the season never had a run.
		LastRun *JobRun `json:"last_run"`
	}

	// SeasonStatsRequest is how many seasons a recompute of all of them
	// queued and how many it skipped because a run was already active.
	SeasonStatsRequest struct {
		Queued  uint `json:"queued"`
		Skipped uint `json:"skipped"`
	}
)

func (t JobType) String() string {
	switch t {
	case SeasonStatsJob:
		return "season_stats"
	case IngestionJob:
		return "ingestion"
	case StadiumPhotosJob:
		return "stadium_photos"
	case TeamRankingsJob:
		return "team_rankings"
	case BroadcastsJob:
		return "broadcasts"
	default:
		return "Unknown"
	}
}

func (s JobStatus) String() string {
	switch s {
	case JobQueued:
		return "queued"
	case JobRunning:
		return "running"
	case JobSucceeded:
		return "succeeded"
	case JobFailed:
		return "failed"
	default:
		return "Unknown"
	}
}

func (s StatsSource) String() string {
	switch s {
	case StatsNone:
		return "none"
	case StatsFIFA:
		return "fifa"
	case StatsDerived:
		return "derived"
	default:
		return "Unknown"
	}
}

// ParseJobType is the inverse of JobType.String; an unknown name is
// SeasonStatsJob.
func ParseJobType(s string) JobType {
	switch s {
	case "ingestion":
		return IngestionJob
	case "stadium_photos":
		return StadiumPhotosJob
	case "team_rankings":
		return TeamRankingsJob
	case "broadcasts":
		return BroadcastsJob
	default:
		return SeasonStatsJob
	}
}

// ParseJobStatus is the inverse of JobStatus.String.
func ParseJobStatus(s string) JobStatus {
	switch s {
	case "queued":
		return JobQueued
	case "running":
		return JobRunning
	case "succeeded":
		return JobSucceeded
	case "failed":
		return JobFailed
	default:
		return JobQueued
	}
}

// ParseStatsSource is the inverse of StatsSource.String; an empty or unknown
// name is StatsNone.
func ParseStatsSource(s string) StatsSource {
	switch s {
	case "fifa":
		return StatsFIFA
	case "derived":
		return StatsDerived
	default:
		return StatsNone
	}
}
