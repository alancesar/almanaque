package job

import "time"

// Type, Status and StatsSource values: the admin jobs whose runs are recorded,
// where a run is in its life, and where a season's stored statistics came from.
const (
	SeasonStatsJob   Type = 0
	IngestionJob     Type = 1
	StadiumPhotosJob Type = 2
	TeamRankingsJob  Type = 3
	BroadcastsJob    Type = 4
	PlayerPhotosJob  Type = 5

	Queued    Status = 0
	Running   Status = 1
	Succeeded Status = 2
	Failed    Status = 3

	StatsNone    StatsSource = 0
	StatsFIFA    StatsSource = 1
	StatsDerived StatsSource = 2
)

type (
	// Type identifies an admin job.
	Type uint

	// Status is the state of an admin job run.
	Status uint

	// StatsSource says where a season's aggregate statistics row came from.
	StatsSource uint

	// Run is one run of an admin job on a season or competition.
	Run struct {
		RunID   uint `json:"run_id"`
		JobType Type `json:"job_type"`
		// SeasonID is the season of a season stats run; zero for an ingestion.
		SeasonID uint `json:"season_id"`
		// CompetitionID is the competition of an ingestion run; zero for a
		// season stats run.
		CompetitionID uint   `json:"competition_id"`
		Force         bool   `json:"force"`
		Status        Status `json:"status"`
		// Recompute is what a season stats run wrote; nil until it finishes.
		Recompute *SeasonRecompute `json:"recompute,omitempty"`
		// StadiumPhotos is what a stadium photos run did; nil until it finishes.
		StadiumPhotos *StadiumPhotosResult `json:"stadium_photos,omitempty"`
		// PlayerPhotos is what a player photos run did; nil until it finishes.
		PlayerPhotos *PlayerPhotosResult `json:"player_photos,omitempty"`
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

	// SeasonRecompute reports what recomputing a season's statistics from its
	// stored matches wrote.
	SeasonRecompute struct {
		SeasonID uint `json:"season_id"`
		// StatsWritten is whether the season's aggregate row was written.
		StatsWritten bool `json:"stats_written"`
		// ScorersWritten is how many top scorer rows were inserted or updated.
		ScorersWritten uint `json:"scorers_written"`
		// ChampionWritten is whether a champion FIFA left empty was derived
		// from the table of the season's final league stage.
		ChampionWritten bool `json:"champion_written"`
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
		// StatsMatchesPlayed is season_stats.matches_played (0 when missing or zeroed).
		StatsMatchesPlayed uint `json:"stats_matches_played"`
		// PlayedMatches is how many matches of the season have match_status = 'Played'.
		PlayedMatches uint `json:"played_matches"`
		// ScorersFIFA and ScorersDerived count the season's top scorer rows by
		// where they came from.
		ScorersFIFA    uint `json:"scorers_fifa"`
		ScorersDerived uint `json:"scorers_derived"`
		// LastRun is nil when the season never had a run.
		LastRun *Run `json:"last_run"`
	}

	// SeasonStatsRequest is how many seasons a recompute of all of them
	// queued and how many it skipped because a run was already active.
	SeasonStatsRequest struct {
		Queued  uint `json:"queued"`
		Skipped uint `json:"skipped"`
	}
)

func (t Type) String() string {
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
	case PlayerPhotosJob:
		return "player_photos"
	default:
		return "Unknown"
	}
}

func (s Status) String() string {
	switch s {
	case Queued:
		return "queued"
	case Running:
		return "running"
	case Succeeded:
		return "succeeded"
	case Failed:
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

// ParseType is the inverse of Type.String; an unknown name is SeasonStatsJob.
func ParseType(s string) Type {
	switch s {
	case "ingestion":
		return IngestionJob
	case "stadium_photos":
		return StadiumPhotosJob
	case "team_rankings":
		return TeamRankingsJob
	case "broadcasts":
		return BroadcastsJob
	case "player_photos":
		return PlayerPhotosJob
	default:
		return SeasonStatsJob
	}
}

// ParseStatus is the inverse of Status.String.
func ParseStatus(s string) Status {
	switch s {
	case "queued":
		return Queued
	case "running":
		return Running
	case "succeeded":
		return Succeeded
	case "failed":
		return Failed
	default:
		return Queued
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
