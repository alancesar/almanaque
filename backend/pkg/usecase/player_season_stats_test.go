package usecase

import (
	"context"
	"errors"
	"math"
	"testing"

	"fifa-dataset/pkg/football"
)

type (
	fakePlayerSeasonStats struct {
		seasons []football.PlayerSeasonStatistics
		ranking []football.PlayerStatRankingEntry
		metric  football.StatMetric
		err     error
	}

	fakeHiddenSeasons struct {
		hidden map[uint]struct{}
	}
)

func (f *fakePlayerSeasonStats) ListPlayerSeasonStatistics(context.Context, uint) ([]football.PlayerSeasonStatistics, error) {
	return f.seasons, f.err
}

func (f *fakePlayerSeasonStats) ListSeasonPlayerStatRanking(
	_ context.Context, _ uint, metric football.StatMetric,
) ([]football.PlayerStatRankingEntry, error) {
	f.metric = metric
	return f.ranking, f.err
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

func TestListSeasonPlayerRanking_UnknownMetric(t *testing.T) {
	t.Parallel()

	_, err := NewListSeasonPlayerRanking(&fakePlayerSeasonStats{}).Execute(context.Background(), 1, "aura")
	if !errors.Is(err, football.ErrInvalidInput) {
		t.Errorf("err = %v, want ErrInvalidInput", err)
	}
}

func TestListSeasonPlayerRanking_RanksAndScalesPer90(t *testing.T) {
	t.Parallel()

	repository := &fakePlayerSeasonStats{ranking: []football.PlayerStatRankingEntry{
		{Player: football.Player{PlayerID: 1}, Value: 6, MinutesPlayed: 180},
		{Player: football.Player{PlayerID: 2}, Value: 5, MinutesPlayed: 89},
	}}

	got, err := NewListSeasonPlayerRanking(repository).Execute(context.Background(), 285023, "xg")
	if err != nil {
		t.Fatal(err)
	}

	if repository.metric.Key != "xg" || got.Metric != "xg" || got.Unit != football.UnitCount {
		t.Errorf("metric = %q/%q unit %q, want xg", repository.metric.Key, got.Metric, got.Unit)
	}

	if got.Entries[0].Rank != 1 || got.Entries[1].Rank != 2 {
		t.Errorf("ranks = %d, %d, want 1, 2", got.Entries[0].Rank, got.Entries[1].Rank)
	}

	if got.Entries[0].Per90 == nil || math.Abs(*got.Entries[0].Per90-3) > 1e-9 {
		t.Errorf("per90 of the first = %v, want 3", got.Entries[0].Per90)
	}

	if got.Entries[1].Per90 != nil {
		t.Errorf("per90 of a player under %d minutes = %v, want nil", football.MinMinutesForPer90Ranking, *got.Entries[1].Per90)
	}
}

func TestListSeasonPlayerRanking_TopSpeedIsNotScaledPer90(t *testing.T) {
	t.Parallel()

	repository := &fakePlayerSeasonStats{ranking: []football.PlayerStatRankingEntry{{Value: 35.3, MinutesPlayed: 400}}}

	got, err := NewListSeasonPlayerRanking(repository).Execute(context.Background(), 285023, "top-speed")
	if err != nil {
		t.Fatal(err)
	}

	if got.Unit != football.UnitKilometersHour || got.Entries[0].Per90 != nil {
		t.Errorf("unit = %q, per90 = %v, want km/h and no per90", got.Unit, got.Entries[0].Per90)
	}
}
