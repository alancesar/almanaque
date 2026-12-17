package admin

import (
	"context"
	"errors"
	"testing"

	"almanaque/internal/testdb"
	"almanaque/pkg/usecase/season"

	"almanaque/internal/database"
	"almanaque/pkg/football"
)

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestFeatureFlags_RoundTrip(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	db := testdb.Open(t)
	repository := database.NewPostgres(db)
	ctx := context.Background()

	// The schema seeds the flag off; the truncate in newBackfillDB leaves it be.
	flags, err := NewListFeatureFlags(repository).Execute(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if len(flags) != 1 || flags[0].Name != season.FlagShowUpcomingSeasons || flags[0].Enabled {
		t.Fatalf("seeded flags = %+v, want %s off", flags, season.FlagShowUpcomingSeasons)
	}

	set := NewSetFeatureFlag(repository)

	on, err := set.Execute(ctx, season.FlagShowUpcomingSeasons, true)
	if err != nil {
		t.Fatal(err)
	}

	if !on.Enabled || on.UpdatedAt.IsZero() {
		t.Errorf("set flag = %+v, want enabled with updated_at", on)
	}

	flags, err = NewListFeatureFlags(repository).Execute(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if !flags[0].Enabled {
		t.Error("flag read back off after being turned on")
	}

	if _, err := set.Execute(ctx, "no-such-flag", true); !errors.Is(err, football.ErrRecordNotFound) {
		t.Errorf("unknown flag error = %v, want football.ErrRecordNotFound", err)
	}

	// Leave the flag off for the next run.
	if _, err := set.Execute(ctx, season.FlagShowUpcomingSeasons, false); err != nil {
		t.Fatal(err)
	}
}
