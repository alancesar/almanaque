package player

import (
	"context"
	"errors"
	"testing"

	"almanaque/internal/testdb"

	"almanaque/internal/database"
	"almanaque/pkg/apperr"
	"almanaque/pkg/football"
)

type (
	fakeAwardClient struct {
		awards []football.SeasonAward
	}

	fakePlayerReader struct {
		query string
	}

	fakeAwardRepository struct {
		saved []football.SeasonAward
	}
)

func (f fakeAwardClient) GetSeasonAwards(context.Context, uint) ([]football.SeasonAward, error) {
	return f.awards, nil
}

func (f *fakeAwardRepository) SaveSeasonAwards(_ context.Context, awards []football.SeasonAward) error {
	f.saved = awards
	return nil
}

func (f *fakePlayerReader) GetPlayerProfile(context.Context, uint) (football.PlayerProfile, error) {
	return football.PlayerProfile{}, nil
}

func (f *fakePlayerReader) SearchPlayers(_ context.Context, query string) ([]football.Player, error) {
	f.query = query
	return []football.Player{{PlayerID: 1}}, nil
}

func TestFetchSeasonAwards_SavesWhatFIFAReturns(t *testing.T) {
	t.Parallel()

	awards := []football.SeasonAward{{SeasonID: 255711, Kind: football.GoldenBall, PlayerID: 229397, TeamID: 1, Position: 1}}
	repository := &fakeAwardRepository{}

	if err := NewFetchSeasonAwards(fakeAwardClient{awards: awards}, repository).
		Execute(t.Context(), football.Season{SeasonID: 255711}); err != nil {
		t.Fatal(err)
	}

	if len(repository.saved) != 1 || repository.saved[0] != awards[0] {
		t.Errorf("saved = %+v, want %+v", repository.saved, awards)
	}
}

func TestSearchPlayers_Query(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		query     string
		wantQuery string
		wantLen   int
	}{
		{"too short", " a ", "", 0},
		{"blank", "   ", "", 0},
		{"trimmed", "  mbappé ", "mbappé", 1},
		{"two letters is enough", "pe", "pe", 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			reader := &fakePlayerReader{}

			got, err := NewSearchPlayers(reader).Execute(t.Context(), tt.query)
			if err != nil {
				t.Fatal(err)
			}

			if reader.query != tt.wantQuery || len(got) != tt.wantLen {
				t.Errorf("query = %q, len = %d, want %q and %d", reader.query, len(got), tt.wantQuery, tt.wantLen)
			}
		})
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestSeasonAwards_RoundTrip(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	const seasonID uint = 255711

	db := testdb.Open(t)
	repository := database.NewPostgres(db)
	ctx := context.Background()

	testdb.SeedWorldCup(t, repository)

	if err := repository.SavePlayers(ctx, []football.Player{
		{PlayerID: 10, Name: "Lionel MESSI", ShortName: "L. MESSI"},
		{PlayerID: 20, Name: "Kylian MBAPPE", ShortName: "K. MBAPPE"},
	}); err != nil {
		t.Fatal(err)
	}

	awards := []football.SeasonAward{
		{SeasonID: seasonID, Kind: football.GoldenBall, PlayerID: 10, TeamID: 1, Position: 1},
		{SeasonID: seasonID, Kind: football.GoldenBoot, PlayerID: 20, TeamID: 2, Position: 1},
		{SeasonID: seasonID, Kind: football.GoldenBoot, PlayerID: 20, TeamID: 2, Position: 1},   // duplicate
		{SeasonID: seasonID, Kind: football.GoldenGlove, PlayerID: 999, TeamID: 1, Position: 1}, // unknown player
	}

	// Saving twice must update, not fail.
	for range 2 {
		if err := repository.SaveSeasonAwards(ctx, awards); err != nil {
			t.Fatal(err)
		}
	}

	all, err := NewListAwards(repository).Execute(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if len(all) != 2 {
		t.Fatalf("awards = %+v, want 2 (duplicate merged, unknown player skipped)", all)
	}

	if all[0].Year != 2022 || all[0].Player.PlayerID == 0 || all[0].Team.TeamID == 0 {
		t.Errorf("award not hydrated: %+v", all[0])
	}

	assertAwardReads(t, repository, seasonID)
}

func assertAwardReads(t *testing.T, repository *database.Postgres, seasonID uint) {
	t.Helper()

	ctx := context.Background()

	bySeason, err := NewListSeasonAwards(repository).Execute(ctx, seasonID)
	if err != nil || len(bySeason) != 2 {
		t.Fatalf("season awards = %+v, err = %v", bySeason, err)
	}

	profile, err := NewGetPlayerProfile(repository).Execute(ctx, 20)
	if err != nil {
		t.Fatal(err)
	}

	if profile.Player.Name != "Kylian MBAPPE" || len(profile.Awards) != 1 || profile.Awards[0].Kind != football.GoldenBoot {
		t.Errorf("profile = %+v", profile)
	}

	if _, err := NewGetPlayerProfile(repository).Execute(ctx, 999); !errors.Is(err, apperr.ErrRecordNotFound) {
		t.Errorf("unknown player err = %v, want ErrRecordNotFound", err)
	}

	found, err := NewSearchPlayers(repository).Execute(ctx, "messi")
	if err != nil || len(found) != 1 || found[0].PlayerID != 10 {
		t.Errorf("search = %+v, err = %v", found, err)
	}

	if found, _ := NewSearchPlayers(repository).Execute(ctx, "100%"); len(found) != 0 {
		t.Errorf("wildcard search = %+v, want none", found)
	}
}
