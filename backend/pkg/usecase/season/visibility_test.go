package season

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"almanaque/internal/testdb"

	"almanaque/internal/database"
	"almanaque/pkg/football"
)

type (
	noHiddenSeasons struct{}

	fakeUpcoming struct {
		seasons []football.Season
		err     error
	}

	fakeFlags struct {
		on bool
	}

	fakeHidden struct {
		ids map[uint]struct{}
		err error
	}

	fakeSeasonLister struct {
		seasons []football.SeasonSummary
	}
)

func (noHiddenSeasons) Hidden(context.Context) (map[uint]struct{}, error) {
	return nil, nil
}

func (f fakeUpcoming) ListUpcomingSeasons(context.Context) ([]football.Season, error) {
	return f.seasons, f.err
}

func (f fakeFlags) Enabled(name string) bool {
	return f.on && name == FlagShowUpcomingSeasons
}

func (f fakeHidden) Hidden(context.Context) (map[uint]struct{}, error) {
	return f.ids, f.err
}

func (f fakeSeasonLister) ListSeasons(context.Context, uint) ([]football.SeasonSummary, error) {
	return f.seasons, nil
}

func TestSeasonVisibility_Hidden(t *testing.T) {
	t.Parallel()

	// The repository orders by competition and start date, but the rule must
	// not depend on it: the next season comes after a later one here.
	seasons := []football.Season{
		upcomingSeason(30, 1, 24),
		upcomingSeason(10, 1, 6),
		upcomingSeason(20, 2, 12),
	}

	tests := []struct {
		name    string
		seasons []football.Season
		on      bool
		want    map[uint]struct{}
	}{
		{"no upcoming", nil, true, map[uint]struct{}{}},
		{"flag off hides every upcoming", seasons, false, map[uint]struct{}{10: {}, 20: {}, 30: {}}},
		{"flag on shows the next of each competition", seasons, true, map[uint]struct{}{30: {}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := NewVisibility(fakeUpcoming{seasons: tt.seasons}, fakeFlags{on: tt.on}).Hidden(t.Context())
			if err != nil {
				t.Fatal(err)
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("hidden = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSeasonVisibility_Visible(t *testing.T) {
	t.Parallel()

	uc := NewVisibility(fakeUpcoming{seasons: []football.Season{upcomingSeason(10, 1, 6)}}, fakeFlags{})

	if visible, err := uc.Visible(t.Context(), 10); err != nil || visible {
		t.Errorf("hidden upcoming = %v, %v, want false", visible, err)
	}

	if visible, err := uc.Visible(t.Context(), 99); err != nil || !visible {
		t.Errorf("started or unknown season = %v, %v, want true", visible, err)
	}

	boom := errors.New("db down")

	if _, err := NewVisibility(fakeUpcoming{err: boom}, fakeFlags{}).Visible(t.Context(), 10); !errors.Is(err, boom) {
		t.Errorf("err = %v, want the repository error", err)
	}
}

func TestListSeasons_HidesSeasons(t *testing.T) {
	t.Parallel()

	lister := fakeSeasonLister{seasons: []football.SeasonSummary{
		{Season: football.Season{SeasonID: 3}},
		{Season: football.Season{SeasonID: 2}},
		{Season: football.Season{SeasonID: 1}},
	}}

	got, err := NewListSeasons(lister, fakeHidden{ids: map[uint]struct{}{3: {}}}).Execute(t.Context(), 17)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 2 || got[0].SeasonID != 2 || got[1].SeasonID != 1 {
		t.Errorf("seasons = %+v, want 2 then 1", got)
	}

	boom := errors.New("flags down")

	if _, err := NewListSeasons(lister, fakeHidden{err: boom}).Execute(t.Context(), 17); !errors.Is(err, boom) {
		t.Errorf("err = %v, want the visibility error", err)
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestSeasonVisibility_Hidden_Database(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	const (
		competitionID uint = 17
		startedID     uint = 255711
		nextID        uint = 285023
		laterID       uint = 285024
	)

	repository := database.NewPostgres(testdb.Open(t))
	ctx := context.Background()

	testdb.SeedWorldCup(t, repository)

	for _, season := range []football.Season{
		{SeasonID: startedID, CompetitionID: competitionID, Name: "2022", StartDate: time.Now().AddDate(-4, 0, 0), EndDate: time.Now().AddDate(-4, 1, 0)},
		{SeasonID: laterID, CompetitionID: competitionID, Name: "2030", StartDate: time.Now().AddDate(4, 0, 0), EndDate: time.Now().AddDate(4, 1, 0)},
		{SeasonID: nextID, CompetitionID: competitionID, Name: "2026", StartDate: time.Now().AddDate(0, 6, 0), EndDate: time.Now().AddDate(0, 7, 0)},
	} {
		if err := repository.SaveSeason(ctx, season); err != nil {
			t.Fatal(err)
		}
	}

	hidden, err := NewVisibility(repository, fakeFlags{on: true}).Hidden(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if _, ok := hidden[laterID]; !ok || len(hidden) != 1 {
		t.Errorf("hidden = %v, want only season %d", hidden, laterID)
	}
}

func upcomingSeason(seasonID, competitionID uint, months int) football.Season {
	return football.Season{
		SeasonID:      seasonID,
		CompetitionID: competitionID,
		StartDate:     time.Now().AddDate(0, months, 0),
	}
}
