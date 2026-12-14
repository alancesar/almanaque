package usecase

import (
	"context"
	"errors"
	"testing"

	"almanaque/internal/database"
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
			PlayerOffID: new(shootoutPlayer),
		})); err != nil {
			t.Fatalf("save details: %v", err)
		}
	}

	assertCount(t, db, "match_substitution_review", 1)
	assertHomeSubstitutions(t, db, 0)

	got, err := NewListSubstitutionReviews(repository).Execute(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}

	if len(got) != 1 {
		t.Fatalf("reviews = %+v, want 1", got)
	}

	review := got[0]
	if review.PlayerOn != nil || review.PlayerOff == nil || review.PlayerOff.PlayerID != shootoutPlayer {
		t.Errorf("sides = off %+v, on %+v, want only the player off", review.PlayerOff, review.PlayerOn)
	}

	// Only the bench of the substituting team: not the starters, and not the
	// player who went off.
	if len(review.Candidates) != 1 || review.Candidates[0].PlayerID != benchPlayer {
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
	incomplete := reviewDetails(football.MatchSubstitutionDetails{PlayerOffID: new(shootoutPlayer)})

	if err := repository.SaveMatchDetails(ctx, incomplete); err != nil {
		t.Fatalf("save details: %v", err)
	}

	if err := resolve.Execute(ctx, reviewMatchID, recomputeHomeID, 0, scorerOne); !errors.Is(err, football.ErrInvalidInput) {
		t.Errorf("a starter: err = %v, want ErrInvalidInput", err)
	}

	if err := resolve.Execute(ctx, reviewMatchID, recomputeHomeID, 9, benchPlayer); !errors.Is(err, football.ErrRecordNotFound) {
		t.Errorf("unknown review: err = %v, want ErrRecordNotFound", err)
	}

	if err := resolve.Execute(ctx, reviewMatchID, recomputeHomeID, 0, benchPlayer); err != nil {
		t.Fatalf("resolve: %v", err)
	}

	var off, on uint
	if err := db.QueryRowContext(ctx, `SELECT player_off_id, player_on_id FROM match_substitution
		WHERE match_id = $1 AND team_id = $2 AND sequence = 0`, reviewMatchID, recomputeHomeID).Scan(&off, &on); err != nil {
		t.Fatalf("stored substitution: %v", err)
	}

	if off != shootoutPlayer || on != benchPlayer {
		t.Errorf("stored off = %d, on = %d, want %d and %d", off, on, shootoutPlayer, benchPlayer)
	}

	assertCount(t, db, "match_substitution_review", 0)

	// The ingestion seeing the same gap again must not send it back to review.
	if err := repository.SaveMatchDetails(ctx, incomplete); err != nil {
		t.Fatalf("save details again: %v", err)
	}

	assertCount(t, db, "match_substitution_review", 0)
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestSubstitutionReview_CompleteSubstitutionClearsTheReview(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	ctx := context.Background()
	db := newReviewDB(t)
	repository := database.NewPostgres(db)

	if err := repository.SaveMatchDetails(ctx, reviewDetails(football.MatchSubstitutionDetails{PlayerOffID: new(shootoutPlayer)})); err != nil {
		t.Fatalf("save incomplete: %v", err)
	}

	if err := repository.SaveMatchDetails(ctx, reviewDetails(football.MatchSubstitutionDetails{
		PlayerOffID: new(shootoutPlayer), PlayerOnID: new(benchPlayer),
	})); err != nil {
		t.Fatalf("save complete: %v", err)
	}

	assertCount(t, db, "match_substitution_review", 0)
	assertHomeSubstitutions(t, db, 1)
}

// newReviewDB seeds the recompute season and gives the home team of match 1 a
// starter who goes off in the substitution under review and a bench player.
func newReviewDB(t *testing.T) *sqlx.DB {
	t.Helper()

	db := newBackfillDB(t)
	seedRecomputeSeason(t, db)

	player := `INSERT INTO match_player (match_id, competition_id, season_id, stage_id, team_id, sequence, player_id,
		status, field_status) VALUES (1, 17, $1, 285073, $2, $3, $4, $5, 'Unknown')`
	mustExec(t, db, player, recomputeSeasonID, recomputeHomeID, 1, shootoutPlayer, "Start")
	mustExec(t, db, player, recomputeSeasonID, recomputeHomeID, 2, benchPlayer, "Sub")

	return db
}

// reviewDetails is match 1's details with one substitution by the home team.
func reviewDetails(substitution football.MatchSubstitutionDetails) football.MatchDetails {
	substitution.TeamID = recomputeHomeID
	substitution.Order = 0
	substitution.Minute = "46'"

	return football.MatchDetails{
		MatchKey: football.MatchKey{
			MatchID: reviewMatchID, CompetitionID: 17, SeasonID: recomputeSeasonID, StageID: 285073,
		},
		HomeTeam: football.TeamSheet{
			TeamID:        recomputeHomeID,
			Substitutions: []football.MatchSubstitutionDetails{substitution},
		},
		AwayTeam: football.TeamSheet{TeamID: recomputeAwayID},
	}
}

func assertHomeSubstitutions(t *testing.T, db *sqlx.DB, want int) {
	t.Helper()

	var got int
	if err := db.Get(&got, `SELECT COUNT(*) FROM match_substitution WHERE match_id = $1 AND team_id = $2`,
		reviewMatchID, recomputeHomeID); err != nil {
		t.Fatal(err)
	}

	if got != want {
		t.Errorf("home substitutions = %d, want %d", got, want)
	}
}
