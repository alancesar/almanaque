package admin

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"

	"almanaque/internal/database"
	"almanaque/internal/testdb"
	"almanaque/pkg/apperr"
	"almanaque/pkg/football"
	"almanaque/pkg/job"
	"almanaque/pkg/usecase/match"
)

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestTeamRankings_UpcomingMatchesUseTheLatestRanking(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	ctx := context.Background()
	repository, newer := newRankedUpcoming(t)

	got, err := match.NewListMatchProbabilities(repository).Execute(ctx, testdb.RecomputeSeasonID)
	if err != nil {
		t.Fatalf("list: %v", err)
	}

	if len(got) != 1 || got[0].MatchID != 91 {
		t.Fatalf("matches = %+v, want only match 91 (92 has an undecided side)", got)
	}

	if got[0].HomePoints != 1950 || got[0].AwayPoints != 1500 || !got[0].PublishedAt.Equal(newer) {
		t.Errorf("points = %v/%v at %v, want the latest ranking of each side", got[0].HomePoints, got[0].AwayPoints, got[0].PublishedAt)
	}

	if sum := got[0].Home + got[0].Draw + got[0].Away; math.Abs(sum-1) > 1e-9 {
		t.Errorf("probability sums to %v", sum)
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestTeamRankings_OneRefreshAtATime(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	ctx := context.Background()
	db := testdb.Open(t)
	repository := database.NewPostgres(db)
	request := NewRequestTeamRankingsRefresh(repository, &fakeRankingPublisher{})

	run, err := request.Execute(ctx)
	if err != nil {
		t.Fatalf("first request: %v", err)
	}

	if _, err := request.Execute(ctx); !errors.Is(err, apperr.ErrConflict) {
		t.Fatalf("second request error = %v, want ErrConflict", err)
	}

	if err := repository.FinishTeamRankingsRun(ctx, run.RunID, job.TeamRankingsResult{Female: 205}, ""); err != nil {
		t.Fatalf("finish: %v", err)
	}

	status, err := NewGetTeamRankingsStatus(repository).Execute(ctx)
	if err != nil || status.LastRun == nil || status.LastRun.TeamRankings == nil || status.LastRun.TeamRankings.Female != 205 {
		t.Fatalf("status = %+v, err = %v, want the run with 205 women", status, err)
	}

	if _, err := request.Execute(ctx); err != nil {
		t.Fatalf("request after the first finished: %v", err)
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestTeamRankings_SavingAgainUpdatesAndStatusListsTheLatest(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	ctx := context.Background()
	repository, newer := newRankedUpcoming(t)

	if err := repository.SaveTeamRankings(ctx, []football.TeamRanking{
		{TeamID: testdb.RecomputeAwayID, Gender: football.Female, Rank: 18, Points: 1600, PublishedAt: newer},
	}); err != nil {
		t.Fatalf("save again: %v", err)
	}

	got, _ := match.NewListMatchProbabilities(repository).Execute(ctx, testdb.RecomputeSeasonID)
	if got[0].AwayPoints != 1600 {
		t.Errorf("away points = %v, want the updated 1600", got[0].AwayPoints)
	}

	genders, err := repository.ListGenderRankings(ctx)
	if err != nil {
		t.Fatalf("status: %v", err)
	}

	if len(genders) != 1 || genders[0].Gender != football.Female || genders[0].Teams != 2 || !genders[0].PublishedAt.Equal(newer) {
		t.Errorf("genders = %+v, want women, 2 teams, latest date", genders)
	}
}

// newRankedUpcoming seeds the recompute season with a match still to be played
// between two ranked teams and another with an undecided side.
func newRankedUpcoming(t *testing.T) (*database.Postgres, time.Time) {
	t.Helper()

	db := testdb.Open(t)
	repository := database.NewPostgres(db)
	testdb.SeedRecomputeSeason(t, db)

	testdb.Exec(t, db, `DELETE FROM team_ranking`)

	upcoming := `INSERT INTO match (match_id, competition_id, season_id, stage_id, date, local_date, home_team_id,
		away_team_id, stadium_id, match_status) VALUES ($1, 17, $2, 285073, $3, $3, $4, $5, 0, 'ToBePlayed')`
	testdb.Exec(t, db, upcoming, 91, testdb.RecomputeSeasonID, "2027-06-01T16:00:00Z", testdb.RecomputeHomeID, testdb.RecomputeAwayID)
	testdb.Exec(t, db, upcoming, 92, testdb.RecomputeSeasonID, "2027-06-02T16:00:00Z", testdb.RecomputeHomeID, nil)

	older := time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC)
	newer := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)

	err := repository.SaveTeamRankings(context.Background(), []football.TeamRanking{
		{TeamID: testdb.RecomputeHomeID, Gender: football.Female, Rank: 3, Points: 1900, PublishedAt: older},
		{TeamID: testdb.RecomputeHomeID, Gender: football.Female, Rank: 2, Points: 1950, PublishedAt: newer},
		{TeamID: testdb.RecomputeAwayID, Gender: football.Female, Rank: 20, Points: 1500, PublishedAt: newer},
	})
	if err != nil {
		t.Fatalf("save: %v", err)
	}

	return repository, newer
}
