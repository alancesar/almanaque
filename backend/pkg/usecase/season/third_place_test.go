package season

import (
	"context"
	"errors"
	"testing"

	"almanaque/internal/testdb"

	"almanaque/internal/database"
	"almanaque/pkg/football"
)

type (
	fakeThirdPlaceClient struct {
		standings []football.Standing
		err       error
	}

	fakeThirdPlaceRepository struct {
		seasonID uint
		saved    []football.Standing
	}
)

func (f fakeThirdPlaceClient) GetThirdPlaceStandings(_ context.Context, _ uint) ([]football.Standing, error) {
	return f.standings, f.err
}

func (f *fakeThirdPlaceRepository) SaveThirdPlaceStandings(_ context.Context, seasonID uint, standings []football.Standing) error {
	f.seasonID, f.saved = seasonID, standings

	return nil
}

func TestFetchThirdPlaceStandings_Execute(t *testing.T) {
	t.Parallel()

	season := football.Season{SeasonID: 285023}

	t.Run("saves the ranking without the undecided teams", func(t *testing.T) {
		t.Parallel()

		c := fakeThirdPlaceClient{standings: []football.Standing{{TeamID: 1, Position: 1}, {TeamID: 0, Position: 2}, {TeamID: 3, Position: 3}}}
		r := &fakeThirdPlaceRepository{}

		if err := NewFetchThirdPlaceStandings(c, r).Execute(t.Context(), season); err != nil {
			t.Fatal(err)
		}

		if r.seasonID != 285023 || len(r.saved) != 2 || r.saved[0].TeamID != 1 || r.saved[1].TeamID != 3 {
			t.Errorf("saved %+v for season %d, want teams 1 and 3 for 285023", r.saved, r.seasonID)
		}
	})

	t.Run("a client error fails the step", func(t *testing.T) {
		t.Parallel()

		boom := errors.New("boom")

		if err := NewFetchThirdPlaceStandings(fakeThirdPlaceClient{err: boom}, &fakeThirdPlaceRepository{}).Execute(t.Context(), season); !errors.Is(err, boom) {
			t.Errorf("err = %v, want %v", err, boom)
		}
	})
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestThirdPlaceStandings_RoundTrip(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	const (
		seasonID uint = 255711
		stageID  uint = 285063
		groupID  uint = 285065
	)

	db := testdb.Open(t)
	repository := database.NewPostgres(db)
	ctx := context.Background()

	testdb.SeedWorldCup(t, repository)
	testdb.Exec(t, db, `INSERT INTO stage (stage_id, season_id, competition_id, name, start_date, end_date, type, "order", created_at, updated_at)
		VALUES ($1, $2, 17, 'First Stage', '2022-11-20', '2022-12-02', 'GroupStage', 1, now(), now())`, stageID, seasonID)
	testdb.Exec(t, db, `INSERT INTO "group" (group_id, season_id, competition_id, stage_id, name, start_date, end_date, "order", created_at, updated_at)
		VALUES ($1, $2, 17, $3, 'Group C', '2022-11-20', '2022-12-02', 3, now(), now())`, groupID, seasonID, stageID)

	uc := NewListThirdPlaceStandings(repository)

	empty, err := uc.Execute(ctx, seasonID)
	if err != nil || empty == nil || len(empty) != 0 {
		t.Fatalf("ranking before saving = %+v, %v, want an empty slice", empty, err)
	}

	line := func(teamID, rank uint, status string) football.Standing {
		return football.Standing{
			SeasonID: seasonID, CompetitionID: 17, StageID: stageID, GroupID: new(groupID), TeamID: teamID,
			Position: rank, Points: 4, QualificationStatus: status,
		}
	}

	if err := repository.SaveThirdPlaceStandings(ctx, seasonID, []football.Standing{line(2, 2, "Eliminated"), line(1, 1, "ConfirmedQualified")}); err != nil {
		t.Fatal(err)
	}

	got, err := uc.Execute(ctx, seasonID)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 2 || got[0].TeamID != 1 || got[0].Position != 1 || got[0].Group.Name != "Group C" || got[1].TeamID != 2 || got[1].QualificationStatus != "Eliminated" {
		t.Fatalf("ranking = %+v, want Argentina first (Group C) then France eliminated", got)
	}

	// A new run replaces the ranking; an empty one leaves it alone.
	if err := repository.SaveThirdPlaceStandings(ctx, seasonID, []football.Standing{line(2, 1, "ConfirmedQualified")}); err != nil {
		t.Fatal(err)
	}

	if err := repository.SaveThirdPlaceStandings(ctx, seasonID, nil); err != nil {
		t.Fatal(err)
	}

	testdb.AssertCount(t, db, "third_place_standing", 1)
}
