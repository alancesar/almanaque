package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"fifa-dataset/pkg/football"
)

type (
	fakeStatisticClient struct {
		teams       map[uint][]football.TeamStatistics
		players     map[uint][]football.PlayerStatistics
		ranking     map[uint]football.PowerRanking
		seasonTeams []football.TeamStatistics
		seasonRank  football.PowerRanking
		asked       []uint
		err         error
	}

	fakeStatisticRepository struct {
		missing     []football.Match
		matchSaved  []football.MatchStatistics
		seasonSaved []football.SeasonStatistics
	}
)

func (f *fakeStatisticClient) GetMatchTeamStatistics(_ context.Context, ifesID uint) ([]football.TeamStatistics, error) {
	f.asked = append(f.asked, ifesID)

	return f.teams[ifesID], f.err
}

func (f *fakeStatisticClient) GetMatchPlayerStatistics(_ context.Context, ifesID uint) ([]football.PlayerStatistics, error) {
	return f.players[ifesID], f.err
}

func (f *fakeStatisticClient) GetMatchPowerRanking(_ context.Context, ifesID uint) (football.PowerRanking, error) {
	return f.ranking[ifesID], f.err
}

func (f *fakeStatisticClient) GetSeasonTeamStatistics(context.Context, uint) ([]football.TeamStatistics, error) {
	return f.seasonTeams, f.err
}

func (f *fakeStatisticClient) GetSeasonPlayerStatistics(context.Context, uint) ([]football.PlayerStatistics, error) {
	return nil, f.err
}

func (f *fakeStatisticClient) GetSeasonPowerRanking(context.Context, uint) (football.PowerRanking, error) {
	return f.seasonRank, f.err
}

func (f *fakeStatisticRepository) ListMatchesMissingStatistics(context.Context, uint) ([]football.Match, error) {
	return f.missing, nil
}

func (f *fakeStatisticRepository) SaveMatchStatistics(_ context.Context, s football.MatchStatistics) error {
	f.matchSaved = append(f.matchSaved, s)

	return nil
}

func (f *fakeStatisticRepository) SaveSeasonStatistics(_ context.Context, s football.SeasonStatistics) error {
	f.seasonSaved = append(f.seasonSaved, s)

	return nil
}

func TestFetchMatchStatistics_SavesEachMissingMatch(t *testing.T) {
	t.Parallel()

	client := &fakeStatisticClient{
		teams: map[uint][]football.TeamStatistics{
			151710: {{TeamID: 43969, Statistics: []football.Statistic{{Name: "Goals", Value: 1}}}},
			128083: {{TeamID: 0, Statistics: []football.Statistic{{Name: "Possession", Value: 12.9}}}},
		},
		ranking: map[uint]football.PowerRanking{
			151710: {Entries: []football.PowerRankingEntry{{PlayerID: 1, Category: "attacking"}}},
		},
	}
	repository := &fakeStatisticRepository{missing: []football.Match{
		{MatchKey: football.MatchKey{MatchID: 400021543}, IFESID: 151710},
		{MatchKey: football.MatchKey{MatchID: 400128145}, IFESID: 128083},
	}}

	if err := NewFetchMatchStatistics(client, repository).Execute(t.Context(), football.Season{SeasonID: 285023}); err != nil {
		t.Fatal(err)
	}

	if len(repository.matchSaved) != 2 {
		t.Fatalf("saved %d matches, want 2", len(repository.matchSaved))
	}

	if got := repository.matchSaved[0]; got.MatchID != 400021543 || len(got.Teams) != 1 || len(got.PowerRanking.Entries) != 1 {
		t.Errorf("first saved = %+v, want match 400021543 with its team and ranking", got)
	}

	// The 2022 final has no power ranking: still saved, with the teams it has.
	if got := repository.matchSaved[1]; got.MatchID != 400128145 || len(got.Teams) != 1 || len(got.PowerRanking.Entries) != 0 {
		t.Errorf("second saved = %+v, want match 400128145 with teams only", got)
	}

	// Asked by IdIFES, never by IdMatch.
	if len(client.asked) != 2 || client.asked[0] != 151710 || client.asked[1] != 128083 {
		t.Errorf("asked = %v, want the two IdIFES", client.asked)
	}
}

func TestFetchMatchStatistics_SkipsAMatchFIFAHasNoDataFor(t *testing.T) {
	t.Parallel()

	repository := &fakeStatisticRepository{missing: []football.Match{
		{MatchKey: football.MatchKey{MatchID: 1}, IFESID: 10},
	}}

	if err := NewFetchMatchStatistics(&fakeStatisticClient{}, repository).Execute(t.Context(), football.Season{SeasonID: 1}); err != nil {
		t.Fatal(err)
	}

	if len(repository.matchSaved) != 0 {
		t.Errorf("saved %d matches, want none", len(repository.matchSaved))
	}
}

func TestFetchMatchStatistics_ClientErrorFailsTheStep(t *testing.T) {
	t.Parallel()

	boom := errors.New("boom")
	repository := &fakeStatisticRepository{missing: []football.Match{{MatchKey: football.MatchKey{MatchID: 1}, IFESID: 10}}}

	err := NewFetchMatchStatistics(&fakeStatisticClient{err: boom}, repository).
		Execute(t.Context(), football.Season{SeasonID: 1})
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v, want %v", err, boom)
	}
}

func TestFetchMatchStatistics_DelayStopsWithTheContext(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	repository := &fakeStatisticRepository{missing: []football.Match{{MatchKey: football.MatchKey{MatchID: 1}, IFESID: 10}}}

	err := NewFetchMatchStatistics(&fakeStatisticClient{}, repository).WithDelay(time.Hour).
		Execute(ctx, football.Season{SeasonID: 1})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
}

func TestFetchSeasonStatistics_SavesWhatFIFAReturns(t *testing.T) {
	t.Parallel()

	client := &fakeStatisticClient{
		seasonTeams: []football.TeamStatistics{{TeamID: 43969, Statistics: []football.Statistic{{Name: "Goals", Value: 16}}}},
	}
	repository := &fakeStatisticRepository{}

	if err := NewFetchSeasonStatistics(client, repository).Execute(t.Context(), football.Season{SeasonID: 285023}); err != nil {
		t.Fatal(err)
	}

	if len(repository.seasonSaved) != 1 || repository.seasonSaved[0].SeasonID != 285023 || len(repository.seasonSaved[0].Teams) != 1 {
		t.Errorf("saved = %+v, want season 285023 with one team", repository.seasonSaved)
	}
}

func TestFetchSeasonStatistics_NoDataSavesNothing(t *testing.T) {
	t.Parallel()

	repository := &fakeStatisticRepository{}

	if err := NewFetchSeasonStatistics(&fakeStatisticClient{}, repository).Execute(t.Context(), football.Season{SeasonID: 1}); err != nil {
		t.Fatal(err)
	}

	if len(repository.seasonSaved) != 0 {
		t.Errorf("saved %d seasons, want none", len(repository.seasonSaved))
	}
}
