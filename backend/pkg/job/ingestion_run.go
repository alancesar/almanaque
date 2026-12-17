package job

import (
	"slices"

	"almanaque/pkg/football"
)

// Step names of the season chain: each is the name of the consumer handler that
// runs it, so the worker and the run history agree on the key.
const (
	StepStages         = "fetch_stages_on_season_saved"
	StepGroups         = "fetch_groups_on_stages_fetched"
	StepStadiums       = "fetch_stadiums_on_groups_fetched"
	StepSquads         = "fetch_squads_on_stadiums_fetched"
	StepMatches        = "fetch_matches_on_squads_fetched"
	StepSeasonSummary  = "fetch_season_summary_on_matches_fetched"
	StepStandings      = "fetch_standings_on_matches_fetched"
	StepThirdPlace     = "fetch_third_place_on_matches_fetched"
	StepTopScorers     = "fetch_top_scorers_on_matches_fetched"
	StepTopAttempts    = "fetch_top_attempts_on_matches_fetched"
	StepTopCards       = "fetch_top_cards_on_matches_fetched"
	StepTopSavers      = "fetch_top_savers_on_matches_fetched"
	StepSeasonAwards   = "fetch_season_awards_on_matches_fetched"
	StepQualifiedTeams = "fetch_qualified_teams_on_matches_fetched"
	StepBroadcasts     = "fetch_broadcasts_on_matches_fetched"
	// The fdh-api steps. They run on MatchesFetched, since the match ones need
	// the matches (and their IdIFES) already stored. The match statistics are one
	// step per resource, so the three run at the same time instead of in turn.
	StepSeasonStatistics      = "fetch_season_statistics_on_matches_fetched"
	StepMatchTeamStatistics   = "fetch_match_team_statistics_on_matches_fetched"
	StepMatchPlayerStatistics = "fetch_match_player_statistics_on_matches_fetched"
	StepMatchPowerRanking     = "fetch_match_power_ranking_on_matches_fetched"
	StepPlayerPhotos          = "fetch_player_photos_on_matches_fetched"
	StepCoaches               = "fetch_coaches_on_matches_fetched"

	StepPending StepStatus = 0
	StepRunning StepStatus = 1
	StepDone    StepStatus = 2
	StepFailed  StepStatus = 3
)

type (
	// StepStatus is the state of one step of a season's ingestion.
	StepStatus uint

	// IngestionStep is one step of a season's ingestion and how it went.
	IngestionStep struct {
		Step   string     `json:"step"`
		Status StepStatus `json:"status"`
		// Error is the last error of the step; empty when it never failed.
		Error string `json:"error"`
	}

	// SeasonIngestion is the progress of one season in an ingestion run.
	SeasonIngestion struct {
		SeasonID    uint   `json:"season_id"`
		SeasonName  string `json:"season_name"`
		StepsTotal  uint   `json:"steps_total"`
		StepsDone   uint   `json:"steps_done"`
		StepsFailed uint   `json:"steps_failed"`
		// Steps is left out of the competition listing; the run detail has it.
		Steps []IngestionStep `json:"steps,omitempty"`
	}

	// IngestionRun is an ingestion run with the progress of each season.
	IngestionRun struct {
		Run
		Seasons []SeasonIngestion `json:"seasons"`
	}

	// AvailableCompetition is a FIFA competition that can be selected for
	// ingestion, enriched with whether it is already stored locally.
	AvailableCompetition struct {
		football.Competition
		Ingested bool `json:"ingested"`
		Seasons  uint `json:"seasons"`
		// LastRun is the competition's latest ingestion run, with the progress
		// per season; nil when it was never ingested through the admin.
		LastRun *IngestionRun `json:"last_run"`
	}
)

func (s StepStatus) String() string {
	switch s {
	case StepPending:
		return "pending"
	case StepRunning:
		return "running"
	case StepDone:
		return "done"
	case StepFailed:
		return "failed"
	default:
		return "Unknown"
	}
}

// IngestionSteps returns the steps every season goes through in an ingestion,
// in chain order.
func IngestionSteps() []string {
	return []string{
		StepStages, StepGroups, StepStadiums, StepSquads, StepMatches,
		StepSeasonSummary, StepStandings, StepThirdPlace, StepTopScorers, StepTopAttempts,
		StepTopCards, StepTopSavers, StepSeasonAwards, StepQualifiedTeams, StepBroadcasts, StepSeasonStatistics,
		StepMatchTeamStatistics, StepMatchPlayerStatistics, StepMatchPowerRanking, StepPlayerPhotos, StepCoaches,
	}
}

// IsIngestionStep reports whether name is one of the IngestionSteps.
func IsIngestionStep(name string) bool {
	return slices.Contains(IngestionSteps(), name)
}

// ParseStepStatus is the inverse of StepStatus.String; an unknown name is
// StepPending.
func ParseStepStatus(s string) StepStatus {
	switch s {
	case "running":
		return StepRunning
	case "done":
		return StepDone
	case "failed":
		return StepFailed
	default:
		return StepPending
	}
}
