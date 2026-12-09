package usecase_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"fifa-dataset/pkg/football"
	"fifa-dataset/pkg/usecase"
)

type (
	fakeAvailableCompetitionClient struct {
		competitions []football.Competition
		err          error
	}

	fakeCompetitionLister struct {
		summaries []football.CompetitionSummary
		err       error
	}

	fakeIngestionPublisher struct {
		competitionIDs []uint
		err            error
	}
)

func (f fakeAvailableCompetitionClient) GetCompetitions(context.Context) ([]football.Competition, error) {
	if f.err != nil {
		return nil, f.err
	}

	return f.competitions, nil
}

func (f fakeCompetitionLister) ListCompetitions(context.Context) ([]football.CompetitionSummary, error) {
	if f.err != nil {
		return nil, f.err
	}

	return f.summaries, nil
}

func (f *fakeIngestionPublisher) PublishIngestionRequested(_ context.Context, competitionID uint) error {
	if f.err != nil {
		return f.err
	}

	f.competitionIDs = append(f.competitionIDs, competitionID)
	return nil
}

func TestListAvailableCompetitions_Execute(t *testing.T) {
	t.Parallel()

	t.Run("enriches catalog with local status and sorts by name", func(t *testing.T) {
		t.Parallel()

		client := fakeAvailableCompetitionClient{
			competitions: []football.Competition{
				{CompetitionID: 17, Name: "FIFA World Cup™", Gender: football.Male, AgeType: football.Main},
				{CompetitionID: 103, Name: "FIFA Women's World Cup™", Gender: football.Female, AgeType: football.Main},
				{CompetitionID: 101, Name: "FIFA Confederations Cup™", Gender: football.Male, AgeType: football.Main},
			},
		}
		repo := fakeCompetitionLister{
			summaries: []football.CompetitionSummary{
				{
					Competition: football.Competition{CompetitionID: 17, Name: "FIFA World Cup™", Gender: football.Male, AgeType: football.Main},
					Seasons:     23,
				},
			},
		}

		got, err := usecase.NewListAvailableCompetitions(client, repo).Execute(t.Context())
		if err != nil {
			t.Fatal(err)
		}

		want := []football.AvailableCompetition{
			{Competition: football.Competition{CompetitionID: 101, Name: "FIFA Confederations Cup™", Gender: football.Male, AgeType: football.Main}, Ingested: false, Seasons: 0},
			{Competition: football.Competition{CompetitionID: 103, Name: "FIFA Women's World Cup™", Gender: football.Female, AgeType: football.Main}, Ingested: false, Seasons: 0},
			{Competition: football.Competition{CompetitionID: 17, Name: "FIFA World Cup™", Gender: football.Male, AgeType: football.Main}, Ingested: true, Seasons: 23},
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got %+v, want %+v", got, want)
		}
	})

	t.Run("propagates FIFA client error", func(t *testing.T) {
		t.Parallel()

		wantErr := errors.New("fifa unavailable")
		_, err := usecase.NewListAvailableCompetitions(
			fakeAvailableCompetitionClient{err: wantErr},
			fakeCompetitionLister{},
		).Execute(t.Context())
		if !errors.Is(err, wantErr) {
			t.Errorf("err = %v, want %v", err, wantErr)
		}
	})

	t.Run("propagates repository error", func(t *testing.T) {
		t.Parallel()

		wantErr := errors.New("db unavailable")
		_, err := usecase.NewListAvailableCompetitions(
			fakeAvailableCompetitionClient{},
			fakeCompetitionLister{err: wantErr},
		).Execute(t.Context())
		if !errors.Is(err, wantErr) {
			t.Errorf("err = %v, want %v", err, wantErr)
		}
	})
}

func TestRequestIngestion_Execute(t *testing.T) {
	t.Parallel()

	t.Run("publishes competition ID", func(t *testing.T) {
		t.Parallel()

		pub := &fakeIngestionPublisher{}
		if err := usecase.NewRequestIngestion(pub).Execute(t.Context(), 103); err != nil {
			t.Fatal(err)
		}

		if len(pub.competitionIDs) != 1 || pub.competitionIDs[0] != 103 {
			t.Errorf("published = %v, want [103]", pub.competitionIDs)
		}
	})

	t.Run("propagates publisher error", func(t *testing.T) {
		t.Parallel()

		wantErr := errors.New("redis unavailable")
		if err := usecase.NewRequestIngestion(&fakeIngestionPublisher{err: wantErr}).Execute(t.Context(), 103); !errors.Is(err, wantErr) {
			t.Errorf("err = %v, want %v", err, wantErr)
		}
	})
}
