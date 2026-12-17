package player

import (
	"context"
	"testing"

	"almanaque/pkg/football"
)

type (
	fakePlayerSeasonStats struct {
		seasons []football.PlayerSeasonStatistics
		err     error
	}

	fakeHiddenSeasons struct {
		hidden map[uint]struct{}
	}
)

func (f *fakePlayerSeasonStats) ListPlayerSeasonStatistics(context.Context, uint) ([]football.PlayerSeasonStatistics, error) {
	return f.seasons, f.err
}

func (f fakeHiddenSeasons) Hidden(context.Context) (map[uint]struct{}, error) {
	return f.hidden, nil
}

func TestGetPlayerSeasonStats_HidesSeasonsAndScalesPer90(t *testing.T) {
	t.Parallel()

	repository := &fakePlayerSeasonStats{seasons: []football.PlayerSeasonStatistics{
		{SeasonID: 285023, MinutesPlayed: 180, Statistics: []football.Statistic{
			{Name: football.StatXG, Value: 3}, {Name: football.StatTopSpeed, Value: 35.3}, {Name: football.StatTimePlayed, Value: 180},
		}},
		{SeasonID: 255711, MinutesPlayed: 450, Statistics: []football.Statistic{
			{Name: football.StatGoals, Value: 5}, {Name: football.StatTotalDistance, Value: 45000},
		}},
	}}

	got, err := NewGetPlayerSeasonStats(repository, fakeHiddenSeasons{hidden: map[uint]struct{}{285023: {}}}).Execute(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 || got[0].SeasonID != 255711 {
		t.Fatalf("seasons = %+v, want only 255711", got)
	}

	per90 := map[string]float64{}
	for _, s := range got[0].Per90 {
		per90[s.Name] = s.Value
	}

	if per90[football.StatGoals] != 1 || per90[football.StatTotalDistance] != 9000 {
		t.Errorf("per90 = %v, want Goals 1 and TotalDistance 9000", per90)
	}
}

func TestGetPlayerSeasonStats_NoStatisticsIsAnEmptyList(t *testing.T) {
	t.Parallel()

	got, err := NewGetPlayerSeasonStats(&fakePlayerSeasonStats{}, fakeHiddenSeasons{}).Execute(context.Background(), 1)
	if err != nil || got == nil || len(got) != 0 {
		t.Errorf("got = %#v, err = %v, want an empty non-nil list", got, err)
	}
}

func TestGetPlayerSeasonStats_NoMinutesHasNoPer90(t *testing.T) {
	t.Parallel()

	repository := &fakePlayerSeasonStats{seasons: []football.PlayerSeasonStatistics{
		{SeasonID: 1, Statistics: []football.Statistic{{Name: football.StatXG, Value: 1}}},
	}}

	got, _ := NewGetPlayerSeasonStats(repository, fakeHiddenSeasons{}).Execute(context.Background(), 1)
	if len(got) != 1 || got[0].Per90 != nil {
		t.Errorf("per90 = %v, want nil", got[0].Per90)
	}
}
