package job_test

import (
	"encoding/json"
	"testing"

	"almanaque/pkg/football"
	"almanaque/pkg/job"
)

func TestType(t *testing.T) {
	t.Parallel()

	cases := []struct {
		typ  job.Type
		want string
	}{
		{job.SeasonStatsJob, "season_stats"},
		{job.IngestionJob, "ingestion"},
		{job.StadiumPhotosJob, "stadium_photos"},
		{job.TeamRankingsJob, "team_rankings"},
		{job.BroadcastsJob, "broadcasts"},
		{job.PlayerPhotosJob, "player_photos"},
	}

	for _, tc := range cases {
		if got := tc.typ.String(); got != tc.want {
			t.Errorf("Type(%d).String() = %q, want %q", tc.typ, got, tc.want)
		}

		if got := job.ParseType(tc.want); got != tc.typ {
			t.Errorf("ParseType(%q) = %d, want %d", tc.want, got, tc.typ)
		}
	}

	if got := job.Type(99).String(); got != "Unknown" {
		t.Errorf("Type(99).String() = %q, want Unknown", got)
	}

	if got := job.ParseType("garbage"); got != job.SeasonStatsJob {
		t.Errorf("ParseType(garbage) = %d, want SeasonStatsJob", got)
	}
}

func TestStatus(t *testing.T) {
	t.Parallel()

	cases := []struct {
		status job.Status
		want   string
	}{
		{job.Queued, "queued"},
		{job.Running, "running"},
		{job.Succeeded, "succeeded"},
		{job.Failed, "failed"},
	}

	for _, tc := range cases {
		if got := tc.status.String(); got != tc.want {
			t.Errorf("Status(%d).String() = %q, want %q", tc.status, got, tc.want)
		}

		if got := job.ParseStatus(tc.want); got != tc.status {
			t.Errorf("ParseStatus(%q) = %d, want %d", tc.want, got, tc.status)
		}
	}

	if got := job.Status(99).String(); got != "Unknown" {
		t.Errorf("Status(99).String() = %q, want Unknown", got)
	}

	if got := job.ParseStatus("garbage"); got != job.Queued {
		t.Errorf("ParseStatus(garbage) = %d, want Queued", got)
	}
}

func TestStatsSource(t *testing.T) {
	t.Parallel()

	cases := []struct {
		src  job.StatsSource
		want string
	}{
		{job.StatsNone, "none"},
		{job.StatsFIFA, "fifa"},
		{job.StatsDerived, "derived"},
	}

	for _, tc := range cases {
		if got := tc.src.String(); got != tc.want {
			t.Errorf("StatsSource(%d).String() = %q, want %q", tc.src, got, tc.want)
		}

		if got := job.ParseStatsSource(tc.want); got != tc.src {
			t.Errorf("ParseStatsSource(%q) = %d, want %d", tc.want, got, tc.src)
		}
	}

	if got := job.StatsSource(99).String(); got != "Unknown" {
		t.Errorf("StatsSource(99).String() = %q, want Unknown", got)
	}

	if got := job.ParseStatsSource("garbage"); got != job.StatsNone {
		t.Errorf("ParseStatsSource(garbage) = %d, want StatsNone", got)
	}
}

func TestStepStatusAndSteps(t *testing.T) {
	t.Parallel()

	cases := []struct {
		status job.StepStatus
		want   string
	}{
		{job.StepPending, "pending"},
		{job.StepRunning, "running"},
		{job.StepDone, "done"},
		{job.StepFailed, "failed"},
	}

	for _, tc := range cases {
		if got := tc.status.String(); got != tc.want {
			t.Errorf("StepStatus(%d).String() = %q, want %q", tc.status, got, tc.want)
		}

		if got := job.ParseStepStatus(tc.want); got != tc.status {
			t.Errorf("ParseStepStatus(%q) = %d, want %d", tc.want, got, tc.status)
		}
	}

	if got := job.StepStatus(99).String(); got != "Unknown" {
		t.Errorf("StepStatus(99).String() = %q, want Unknown", got)
	}

	if got := job.ParseStepStatus("garbage"); got != job.StepPending {
		t.Errorf("ParseStepStatus(garbage) = %d, want StepPending", got)
	}

	for _, step := range job.IngestionSteps() {
		if !job.IsIngestionStep(step) {
			t.Errorf("IsIngestionStep(%q) = false, want true", step)
		}
	}

	if job.IsIngestionStep("not_a_step") {
		t.Error("IsIngestionStep(not_a_step) = true, want false")
	}
}

func TestStadiumPhotoStatus(t *testing.T) {
	t.Parallel()

	cases := []struct {
		status job.StadiumPhotoStatus
		want   string
	}{
		{job.PhotoMissing, "missing"},
		{job.PhotoStored, "stored"},
		{job.PhotoFailed, "failed"},
		{job.PhotoNoSource, "no_source"},
		{job.StadiumPhotoStatus(99), "Unknown"},
	}

	for _, tc := range cases {
		if got := tc.status.String(); got != tc.want {
			t.Errorf("StadiumPhotoStatus(%d).String() = %q, want %q", tc.status, got, tc.want)
		}
	}
}

func TestSubstitutionReview_MissingOn(t *testing.T) {
	t.Parallel()

	if !(job.SubstitutionReview{PlayerOff: &job.ReviewPlayer{PlayerID: 1}}).MissingOn() {
		t.Error("MissingOn() = false when PlayerOn is nil")
	}

	if (job.SubstitutionReview{PlayerOn: &job.ReviewPlayer{PlayerID: 2}}).MissingOn() {
		t.Error("MissingOn() = true when PlayerOn is non-nil")
	}
}

func TestEmbeddedJSONWireFormat(t *testing.T) {
	t.Parallel()

	ac := job.AvailableCompetition{
		Competition: football.Competition{
			CompetitionID: 17,
			Name:          "FIFA World Cup",
			Gender:        football.Male,
			AgeType:       football.Main,
		},
		Ingested: true,
		Seasons:  22,
		LastRun: &job.IngestionRun{
			Run: job.Run{
				RunID:         5,
				JobType:       job.IngestionJob,
				CompetitionID: 17,
				Status:        job.Succeeded,
			},
			Seasons: []job.SeasonIngestion{{SeasonID: 255711, StepsTotal: 21, StepsDone: 21}},
		},
	}

	raw, err := json.Marshal(ac)
	if err != nil {
		t.Fatalf("marshal AvailableCompetition: %v", err)
	}

	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal AvailableCompetition: %v", err)
	}

	for _, key := range []string{"competition_id", "name", "gender", "age_type", "ingested", "seasons", "last_run"} {
		if _, ok := decoded[key]; !ok {
			t.Errorf("AvailableCompetition JSON missing top-level key %q: %s", key, raw)
		}
	}

	lastRun, ok := decoded["last_run"].(map[string]any)
	if !ok {
		t.Fatalf("last_run is not an object: %s", raw)
	}

	for _, key := range []string{"run_id", "job_type", "competition_id", "status", "seasons"} {
		if _, ok := lastRun[key]; !ok {
			t.Errorf("IngestionRun JSON missing top-level key %q: %s", key, raw)
		}
	}
}
