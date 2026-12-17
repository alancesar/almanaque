package season

import (
	"context"
	"errors"
	"slices"
	"testing"

	"almanaque/internal/testdb"

	"almanaque/internal/database"
	"almanaque/pkg/apperr"
	"almanaque/pkg/football"
)

type (
	fakeQualifiedTeamClient struct {
		qualified []football.QualifiedTeam
		err       error
		fetched   []uint
	}

	fakeQualifiedTeamRepository struct {
		stored  map[uint]struct{}
		saved   []uint
		linked  []uint
		linkErr error
	}
)

func (f *fakeQualifiedTeamClient) GetQualifiedTeams(_ context.Context, _ uint) ([]football.QualifiedTeam, error) {
	return f.qualified, f.err
}

func (f *fakeQualifiedTeamClient) GetTeam(_ context.Context, teamID uint) (football.Team, error) {
	f.fetched = append(f.fetched, teamID)

	return football.Team{TeamID: teamID}, nil
}

func (f *fakeQualifiedTeamRepository) GetTeamByID(_ context.Context, teamID uint) (football.Team, error) {
	if _, ok := f.stored[teamID]; ok {
		return football.Team{TeamID: teamID}, nil
	}

	return football.Team{}, apperr.ErrRecordNotFound
}

func (f *fakeQualifiedTeamRepository) SaveTeam(_ context.Context, team football.Team) error {
	f.saved = append(f.saved, team.TeamID)

	return nil
}

func (f *fakeQualifiedTeamRepository) SaveSeasonQualifiedTeams(_ context.Context, _ uint, teamIDs []uint) error {
	f.linked = teamIDs

	return f.linkErr
}

func TestFetchQualifiedTeams_Execute(t *testing.T) {
	t.Parallel()

	season := football.Season{SeasonID: 289120, CompetitionID: 103}

	t.Run("fetches only the teams not stored and links every one", func(t *testing.T) {
		t.Parallel()

		c := &fakeQualifiedTeamClient{qualified: []football.QualifiedTeam{{TeamID: 10}, {TeamID: 20}, {TeamID: 0}}}
		r := &fakeQualifiedTeamRepository{stored: map[uint]struct{}{10: {}}}

		if err := NewFetchQualifiedTeams(c, r).Execute(t.Context(), season); err != nil {
			t.Fatal(err)
		}

		if !slices.Equal(c.fetched, []uint{20}) || !slices.Equal(r.saved, []uint{20}) {
			t.Errorf("fetched %v and saved %v, want only team 20", c.fetched, r.saved)
		}

		if !slices.Equal(r.linked, []uint{10, 20}) {
			t.Errorf("linked = %v, want [10 20] (the undecided team 0 is left out)", r.linked)
		}
	})

	t.Run("a season without a list stores nothing", func(t *testing.T) {
		t.Parallel()

		r := &fakeQualifiedTeamRepository{}

		if err := NewFetchQualifiedTeams(&fakeQualifiedTeamClient{}, r).Execute(t.Context(), season); err != nil {
			t.Fatal(err)
		}

		if len(r.saved) != 0 || len(r.linked) != 0 {
			t.Errorf("saved %v and linked %v, want nothing", r.saved, r.linked)
		}
	})

	t.Run("a client error fails the step", func(t *testing.T) {
		t.Parallel()

		boom := errors.New("boom")
		c := &fakeQualifiedTeamClient{err: boom}

		if err := NewFetchQualifiedTeams(c, &fakeQualifiedTeamRepository{}).Execute(t.Context(), season); !errors.Is(err, boom) {
			t.Errorf("err = %v, want %v", err, boom)
		}
	})
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestSeasonQualifiedTeams_RoundTrip(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	const (
		seasonID uint = 255711
		qatarID  uint = 4
	)

	db := testdb.Open(t)
	repository := database.NewPostgres(db)
	ctx := context.Background()

	testdb.SeedWorldCup(t, repository)

	// Qatar is in no stored match: only the qualified list names it.
	for range 2 {
		if err := repository.SaveSeasonQualifiedTeams(ctx, seasonID, []uint{qatarID}); err != nil {
			t.Fatal(err)
		}
	}

	got, err := NewListTeams(repository).Execute(ctx, seasonID)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 || got[0].TeamID != qatarID || got[0].GroupID != nil || got[0].Played != 0 {
		t.Fatalf("teams = %+v, want only Qatar, with no group line", got)
	}

	testdb.AssertCount(t, db, "season_qualified_team", 1)
}
