package team

import (
	"context"
	"errors"
	"slices"
	"testing"

	"almanaque/pkg/apperr"
	"almanaque/pkg/football"
)

type (
	fakeCoachClient struct {
		coaches []football.Coach
		err     error
		fetched []uint
	}

	fakeCoachRepository struct {
		stored  map[uint]struct{}
		saved   []uint
		coaches []football.Coach
		err     error
	}
)

func (f *fakeCoachClient) GetCoaches(_ context.Context, _ uint) ([]football.Coach, error) {
	return f.coaches, f.err
}

func (f *fakeCoachClient) GetTeam(_ context.Context, teamID uint) (football.Team, error) {
	f.fetched = append(f.fetched, teamID)

	return football.Team{TeamID: teamID}, nil
}

func (f *fakeCoachRepository) GetTeamByID(_ context.Context, teamID uint) (football.Team, error) {
	if _, ok := f.stored[teamID]; ok {
		return football.Team{TeamID: teamID}, nil
	}

	return football.Team{}, apperr.ErrRecordNotFound
}

func (f *fakeCoachRepository) SaveTeam(_ context.Context, team football.Team) error {
	f.saved = append(f.saved, team.TeamID)

	return nil
}

func (f *fakeCoachRepository) SaveCoaches(_ context.Context, coaches []football.Coach) error {
	f.coaches = coaches

	return f.err
}

func TestFetchCoaches_Execute(t *testing.T) {
	t.Parallel()

	season := football.Season{SeasonID: 255711}
	coaches := []football.Coach{
		{CoachID: 1, TeamID: 10, SeasonID: 255711, Role: football.Manager},
		{CoachID: 2, TeamID: 10, SeasonID: 255711, Role: football.AssistantManager},
		{CoachID: 3, TeamID: 20, SeasonID: 255711, Role: football.Manager},
	}

	t.Run("fetches each team not stored once and saves every coach", func(t *testing.T) {
		t.Parallel()

		c := &fakeCoachClient{coaches: coaches}
		r := &fakeCoachRepository{stored: map[uint]struct{}{10: {}}}

		if err := NewFetchCoaches(c, r).Execute(t.Context(), season); err != nil {
			t.Fatal(err)
		}

		if !slices.Equal(c.fetched, []uint{20}) || !slices.Equal(r.saved, []uint{20}) {
			t.Fatalf("fetched %v, saved %v, want only team 20", c.fetched, r.saved)
		}

		if len(r.coaches) != 3 {
			t.Fatalf("saved %d coaches, want 3", len(r.coaches))
		}
	})

	t.Run("an edition without coaches saves nothing and succeeds", func(t *testing.T) {
		t.Parallel()

		r := &fakeCoachRepository{}

		if err := NewFetchCoaches(&fakeCoachClient{}, r).Execute(t.Context(), season); err != nil {
			t.Fatal(err)
		}

		if len(r.coaches) != 0 {
			t.Fatalf("saved %v, want none", r.coaches)
		}
	})

	t.Run("a client error stops before saving", func(t *testing.T) {
		t.Parallel()

		wantErr := errors.New("fifa down")
		r := &fakeCoachRepository{}

		if err := NewFetchCoaches(&fakeCoachClient{err: wantErr}, r).Execute(t.Context(), season); !errors.Is(err, wantErr) || r.coaches != nil {
			t.Fatalf("err = %v, saved = %v", err, r.coaches)
		}
	})

	t.Run("a repository error is returned", func(t *testing.T) {
		t.Parallel()

		wantErr := errors.New("db down")
		r := &fakeCoachRepository{stored: map[uint]struct{}{10: {}, 20: {}}, err: wantErr}

		if err := NewFetchCoaches(&fakeCoachClient{coaches: coaches}, r).Execute(t.Context(), season); !errors.Is(err, wantErr) {
			t.Fatalf("err = %v, want the repository error", err)
		}
	})
}
