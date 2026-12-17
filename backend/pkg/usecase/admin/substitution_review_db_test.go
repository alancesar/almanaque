package admin

import (
	"context"
	"errors"
	"testing"

	"almanaque/internal/testdb"

	"almanaque/internal/database"
	"almanaque/pkg/apperr"
	"almanaque/pkg/football"

	"github.com/jmoiron/sqlx"
)

const (
	reviewMatchID uint = 1
)

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestSubstitutionReview_IncompleteSubstitutionWaitsForReview(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	ctx := context.Background()
	db := newReviewDB(t)
	repository := database.NewPostgres(db)

	// Saving twice must not duplicate the review.
	for range 2 {
		if err := repository.SaveMatchDetails(ctx, reviewDetails(football.MatchSubstitutionDetails{
			PlayerOffID: new(testdb.ShootoutPlayer),
		})); err != nil {
			t.Fatalf("save details: %v", err)
		}
	}

	testdb.AssertCount(t, db, "match_substitution_review", 1)
	assertHomeSubstitutions(t, db, 0)

	got, err := NewListSubstitutionReviews(repository).Execute(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}

	if len(got) != 1 {
		t.Fatalf("reviews = %+v, want 1", got)
	}

	review := got[0]
	if review.PlayerOn != nil || review.PlayerOff == nil || review.PlayerOff.PlayerID != testdb.ShootoutPlayer {
		t.Errorf("sides = off %+v, on %+v, want only the player off", review.PlayerOff, review.PlayerOn)
	}

	// Only the bench of the substituting team: not the starters, and not the
	// player who went off.
	if len(review.Candidates) != 1 || review.Candidates[0].PlayerID != testdb.BenchPlayer {
		t.Errorf("candidates = %+v, want only the bench player", review.Candidates)
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestSubstitutionReview_ResolveStoresTheSubstitution(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	ctx := context.Background()
	db := newReviewDB(t)
	repository := database.NewPostgres(db)
	resolve := NewResolveSubstitutionReview(repository)
	incomplete := reviewDetails(football.MatchSubstitutionDetails{PlayerOffID: new(testdb.ShootoutPlayer)})

	if err := repository.SaveMatchDetails(ctx, incomplete); err != nil {
		t.Fatalf("save details: %v", err)
	}

	if err := resolve.Execute(ctx, reviewMatchID, testdb.RecomputeHomeID, 0, testdb.ScorerOne); !errors.Is(err, apperr.ErrInvalidInput) {
		t.Errorf("a starter: err = %v, want ErrInvalidInput", err)
	}

	if err := resolve.Execute(ctx, reviewMatchID, testdb.RecomputeHomeID, 9, testdb.BenchPlayer); !errors.Is(err, apperr.ErrRecordNotFound) {
		t.Errorf("unknown review: err = %v, want ErrRecordNotFound", err)
	}

	if err := resolve.Execute(ctx, reviewMatchID, testdb.RecomputeHomeID, 0, testdb.BenchPlayer); err != nil {
		t.Fatalf("resolve: %v", err)
	}

	var off, on uint
	if err := db.QueryRowContext(ctx, `SELECT player_off_id, player_on_id FROM match_substitution
		WHERE match_id = $1 AND team_id = $2 AND sequence = 0`, reviewMatchID, testdb.RecomputeHomeID).Scan(&off, &on); err != nil {
		t.Fatalf("stored substitution: %v", err)
	}

	if off != testdb.ShootoutPlayer || on != testdb.BenchPlayer {
		t.Errorf("stored off = %d, on = %d, want %d and %d", off, on, testdb.ShootoutPlayer, testdb.BenchPlayer)
	}

	testdb.AssertCount(t, db, "match_substitution_review", 0)

	// The ingestion seeing the same gap again must not send it back to review.
	if err := repository.SaveMatchDetails(ctx, incomplete); err != nil {
		t.Fatalf("save details again: %v", err)
	}

	testdb.AssertCount(t, db, "match_substitution_review", 0)
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestSubstitutionReview_CompleteSubstitutionClearsTheReview(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	ctx := context.Background()
	db := newReviewDB(t)
	repository := database.NewPostgres(db)

	if err := repository.SaveMatchDetails(ctx, reviewDetails(football.MatchSubstitutionDetails{PlayerOffID: new(testdb.ShootoutPlayer)})); err != nil {
		t.Fatalf("save incomplete: %v", err)
	}

	if err := repository.SaveMatchDetails(ctx, reviewDetails(football.MatchSubstitutionDetails{
		PlayerOffID: new(testdb.ShootoutPlayer), PlayerOnID: new(testdb.BenchPlayer),
	})); err != nil {
		t.Fatalf("save complete: %v", err)
	}

	testdb.AssertCount(t, db, "match_substitution_review", 0)
	assertHomeSubstitutions(t, db, 1)
}

// newReviewDB seeds the recompute season and gives the home team of match 1 a
// starter who goes off in the substitution under review and a bench player.
func newReviewDB(t *testing.T) *sqlx.DB {
	t.Helper()

	db := testdb.Open(t)
	testdb.SeedRecomputeSeason(t, db)

	player := `INSERT INTO match_player (match_id, competition_id, season_id, stage_id, team_id, sequence, player_id,
		status, field_status) VALUES (1, 17, $1, 285073, $2, $3, $4, $5, 'Unknown')`
	testdb.Exec(t, db, player, testdb.RecomputeSeasonID, testdb.RecomputeHomeID, 1, testdb.ShootoutPlayer, "Start")
	testdb.Exec(t, db, player, testdb.RecomputeSeasonID, testdb.RecomputeHomeID, 2, testdb.BenchPlayer, "Sub")

	return db
}

// reviewDetails is match 1's details with one substitution by the home team.
func reviewDetails(substitution football.MatchSubstitutionDetails) football.MatchDetails {
	substitution.TeamID = testdb.RecomputeHomeID
	substitution.Order = 0
	substitution.Minute = "46'"

	return football.MatchDetails{
		MatchKey: football.MatchKey{
			MatchID: reviewMatchID, CompetitionID: 17, SeasonID: testdb.RecomputeSeasonID, StageID: 285073,
		},
		HomeTeam: football.TeamSheet{
			TeamID:        testdb.RecomputeHomeID,
			Substitutions: []football.MatchSubstitutionDetails{substitution},
		},
		AwayTeam: football.TeamSheet{TeamID: testdb.RecomputeAwayID},
	}
}

func assertHomeSubstitutions(t *testing.T, db *sqlx.DB, want int) {
	t.Helper()

	var got int
	if err := db.Get(&got, `SELECT COUNT(*) FROM match_substitution WHERE match_id = $1 AND team_id = $2`,
		reviewMatchID, testdb.RecomputeHomeID); err != nil {
		t.Fatal(err)
	}

	if got != want {
		t.Errorf("home substitutions = %d, want %d", got, want)
	}
}
