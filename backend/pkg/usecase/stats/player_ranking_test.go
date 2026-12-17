package stats

import (
	"context"
	"errors"
	"math"
	"testing"

	"almanaque/pkg/apperr"
	"almanaque/pkg/football"
)

type (
	fakePlayerRankingReader struct {
		ranking []football.PlayerStatRankingEntry
		metric  football.StatMetric
		err     error
	}
)

func (f *fakePlayerRankingReader) ListSeasonPlayerStatRanking(
	_ context.Context, _ uint, metric football.StatMetric,
) ([]football.PlayerStatRankingEntry, error) {
	f.metric = metric
	return f.ranking, f.err
}

func TestListSeasonPlayerRanking_UnknownMetric(t *testing.T) {
	t.Parallel()

	_, err := NewListSeasonPlayerRanking(&fakePlayerRankingReader{}).Execute(context.Background(), 1, "aura")
	if !errors.Is(err, apperr.ErrInvalidInput) {
		t.Errorf("err = %v, want ErrInvalidInput", err)
	}
}

func TestListSeasonPlayerRanking_RanksAndScalesPer90(t *testing.T) {
	t.Parallel()

	repository := &fakePlayerRankingReader{ranking: []football.PlayerStatRankingEntry{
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

	repository := &fakePlayerRankingReader{ranking: []football.PlayerStatRankingEntry{{Value: 35.3, MinutesPlayed: 400}}}

	got, err := NewListSeasonPlayerRanking(repository).Execute(context.Background(), 285023, "top-speed")
	if err != nil {
		t.Fatal(err)
	}

	if got.Unit != football.UnitKilometersHour || got.Entries[0].Per90 != nil {
		t.Errorf("unit = %q, per90 = %v, want km/h and no per90", got.Unit, got.Entries[0].Per90)
	}
}
