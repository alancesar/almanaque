package season_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"almanaque/internal/database"
	"almanaque/internal/testdb"
	"almanaque/pkg/football"
	"almanaque/pkg/usecase/season"
)

type (
	fakeRunning struct {
		seasons []football.Season
		err     error
	}

	fakeRefreshPublisher struct {
		published []uint
		failOn    uint
		err       error
	}
)

func (f fakeRunning) ListRunningSeasons(context.Context) ([]football.Season, error) {
	return f.seasons, f.err
}

func (f *fakeRefreshPublisher) PublishSquadsFetched(_ context.Context, s football.Season) error {
	if s.SeasonID == f.failOn {
		return f.err
	}

	f.published = append(f.published, s.SeasonID)

	return nil
}

func TestRefreshRunning_Execute(t *testing.T) {
	t.Parallel()

	errBroker := errors.New("broker down")
	errDatabase := errors.New("database down")
	running := []football.Season{{SeasonID: 1}, {SeasonID: 2}, {SeasonID: 3}}

	tests := []struct {
		name    string
		reader  fakeRunning
		failOn  uint
		want    []uint
		wantErr error
	}{
		{name: "publishes every running season", reader: fakeRunning{seasons: running}, want: []uint{1, 2, 3}},
		{name: "publishes nothing without one"},
		{name: "goes on after a season that fails", reader: fakeRunning{seasons: running}, failOn: 2, want: []uint{1, 3}, wantErr: errBroker},
		{name: "reports a failed read", reader: fakeRunning{err: errDatabase}, wantErr: errDatabase},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			publisher := &fakeRefreshPublisher{failOn: tt.failOn, err: errBroker}

			count, err := season.NewRefreshRunning(tt.reader, publisher).Execute(t.Context())
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("Execute() error = %v, want %v", err, tt.wantErr)
			}

			if count != len(tt.want) {
				t.Errorf("Execute() = %d, want %d", count, len(tt.want))
			}

			if !slices.Equal(publisher.published, tt.want) {
				t.Errorf("published = %v, want %v", publisher.published, tt.want)
			}
		})
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestListRunningSeasons(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	db := testdb.Open(t)
	repository := database.NewPostgres(db)

	testdb.SeedWorldCup(t, repository) // Qatar 2022, over long ago

	now := time.Now()
	for _, s := range []football.Season{
		{SeasonID: 1, Name: "Running", StartDate: now.Add(-48 * time.Hour), EndDate: now.Add(48 * time.Hour)},
		{SeasonID: 2, Name: "Ended less than a day ago", StartDate: now.Add(-72 * time.Hour), EndDate: now.Add(-23 * time.Hour)},
		{SeasonID: 3, Name: "Ended more than a day ago", StartDate: now.Add(-72 * time.Hour), EndDate: now.Add(-25 * time.Hour)},
		{SeasonID: 4, Name: "Upcoming", StartDate: now.Add(time.Hour), EndDate: now.Add(48 * time.Hour)},
		{SeasonID: 5, Name: "Without dates"},
	} {
		s.CompetitionID = 17
		if err := repository.SaveSeason(t.Context(), s); err != nil {
			t.Fatal(err)
		}
	}

	seasons, err := repository.ListRunningSeasons(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	got := make([]uint, len(seasons))
	for i, s := range seasons {
		got[i] = s.SeasonID
	}

	// By start date.
	if want := []uint{2, 1}; !slices.Equal(got, want) {
		t.Fatalf("ListRunningSeasons() = %v, want %v", got, want)
	}

	// The event carries the whole season: consumers read more than its ID.
	if seasons[0].CompetitionID != 17 || seasons[0].EndDate.IsZero() {
		t.Errorf("season = %+v, want its competition and dates", seasons[0])
	}
}
