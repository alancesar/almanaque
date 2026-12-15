package usecase

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"almanaque/pkg/football"
)

type (
	fakeStatisticClient struct {
		teams       map[uint][]football.TeamStatistics
		players     map[uint][]football.PlayerStatistics
		ranking     map[uint]football.PowerRanking
		seasonTeams []football.TeamStatistics
		seasonRank  football.PowerRanking
		askedTeams  []uint
		askedPlayer []uint
		askedRank   []uint
		err         error
	}

	fakeStatisticRepository struct {
		missing      []football.Match
		teamsSaved   map[uint][]football.TeamStatistics
		playersSaved map[uint][]football.PlayerStatistics
		rankSaved    map[uint]football.PowerRanking
		seasonSaved  []football.SeasonStatistics
	}
)

func (f *fakeStatisticClient) GetMatchTeamStatistics(_ context.Context, ifesID uint) ([]football.TeamStatistics, error) {
	f.askedTeams = append(f.askedTeams, ifesID)

	return f.teams[ifesID], f.err
}

func (f *fakeStatisticClient) GetMatchPlayerStatistics(_ context.Context, ifesID uint) ([]football.PlayerStatistics, error) {
	f.askedPlayer = append(f.askedPlayer, ifesID)

	return f.players[ifesID], f.err
}

func (f *fakeStatisticClient) GetMatchPowerRanking(_ context.Context, ifesID uint) (football.PowerRanking, error) {
	f.askedRank = append(f.askedRank, ifesID)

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

func (f *fakeStatisticRepository) ListMatchesMissingTeamStatistics(context.Context, uint) ([]football.Match, error) {
	return f.missing, nil
}

func (f *fakeStatisticRepository) ListMatchesMissingPlayerStatistics(context.Context, uint) ([]football.Match, error) {
	return f.missing, nil
}

func (f *fakeStatisticRepository) ListMatchesMissingPowerRanking(context.Context, uint) ([]football.Match, error) {
	return f.missing, nil
}

func (f *fakeStatisticRepository) SaveMatchTeamStatistics(_ context.Context, matchID uint, teams []football.TeamStatistics) error {
	if f.teamsSaved == nil {
		f.teamsSaved = map[uint][]football.TeamStatistics{}
	}

	f.teamsSaved[matchID] = teams

	return nil
}

func (f *fakeStatisticRepository) SaveMatchPlayerStatistics(_ context.Context, matchID uint, players []football.PlayerStatistics) error {
	if f.playersSaved == nil {
		f.playersSaved = map[uint][]football.PlayerStatistics{}
	}

	f.playersSaved[matchID] = players

	return nil
}

func (f *fakeStatisticRepository) SaveMatchPowerRanking(_ context.Context, matchID uint, ranking football.PowerRanking) error {
	if f.rankSaved == nil {
		f.rankSaved = map[uint]football.PowerRanking{}
	}

	f.rankSaved[matchID] = ranking

	return nil
}

func (f *fakeStatisticRepository) SaveSeasonStatistics(_ context.Context, s football.SeasonStatistics) error {
	f.seasonSaved = append(f.seasonSaved, s)

	return nil
}

func TestFetchMatchStatistics_SavesEachResourceOfEachMissingMatch(t *testing.T) {
	t.Parallel()

	client := &fakeStatisticClient{
		teams: map[uint][]football.TeamStatistics{
			151710: {{TeamID: 43969, Statistics: []football.Statistic{{Name: "Goals", Value: 1}}}},
			128083: {{TeamID: 0, Statistics: []football.Statistic{{Name: "Possession", Value: 12.9}}}},
		},
		players: map[uint][]football.PlayerStatistics{
			151710: {{PlayerID: 7, Statistics: []football.Statistic{{Name: "Goals", Value: 1}}}},
		},
		ranking: map[uint]football.PowerRanking{
			151710: {Entries: []football.PowerRankingEntry{{PlayerID: 1, Category: "attacking"}}},
		},
	}
	repository := &fakeStatisticRepository{missing: []football.Match{
		{MatchKey: football.MatchKey{MatchID: 400021543}, IFESID: 151710},
		{MatchKey: football.MatchKey{MatchID: 400128145}, IFESID: 128083},
	}}
	season := football.Season{SeasonID: 285023}

	if err := NewFetchMatchTeamStatistics(client, repository).Execute(t.Context(), season); err != nil {
		t.Fatal(err)
	}

	if err := NewFetchMatchPlayerStatistics(client, repository).Execute(t.Context(), season); err != nil {
		t.Fatal(err)
	}

	if err := NewFetchMatchPowerRanking(client, repository).Execute(t.Context(), season); err != nil {
		t.Fatal(err)
	}

	if len(repository.teamsSaved) != 2 || len(repository.teamsSaved[400021543]) != 1 || len(repository.teamsSaved[400128145]) != 1 {
		t.Errorf("teams saved = %+v, want both matches with their team", repository.teamsSaved)
	}

	// Only the first match has player statistics and a power ranking (the 2022
	// final has no ranking): the other is skipped, not saved empty.
	if len(repository.playersSaved) != 1 || len(repository.playersSaved[400021543]) != 1 {
		t.Errorf("players saved = %+v, want only match 400021543", repository.playersSaved)
	}

	if len(repository.rankSaved) != 1 || len(repository.rankSaved[400021543].Entries) != 1 {
		t.Errorf("ranking saved = %+v, want only match 400021543", repository.rankSaved)
	}

	// Each resource asks for each match once, by IdIFES and never by IdMatch.
	want := []uint{151710, 128083}
	for name, asked := range map[string][]uint{"teams": client.askedTeams, "players": client.askedPlayer, "ranking": client.askedRank} {
		if !slices.Equal(asked, want) {
			t.Errorf("%s asked = %v, want %v", name, asked, want)
		}
	}
}

func TestFetchMatchStatistics_SkipsAMatchFIFAHasNoDataFor(t *testing.T) {
	t.Parallel()

	repository := &fakeStatisticRepository{missing: []football.Match{
		{MatchKey: football.MatchKey{MatchID: 1}, IFESID: 10},
	}}
	season := football.Season{SeasonID: 1}

	for _, run := range []func() error{
		func() error {
			return NewFetchMatchTeamStatistics(&fakeStatisticClient{}, repository).Execute(t.Context(), season)
		},
		func() error {
			return NewFetchMatchPlayerStatistics(&fakeStatisticClient{}, repository).Execute(t.Context(), season)
		},
		func() error {
			return NewFetchMatchPowerRanking(&fakeStatisticClient{}, repository).Execute(t.Context(), season)
		},
	} {
		if err := run(); err != nil {
			t.Fatal(err)
		}
	}

	if len(repository.teamsSaved)+len(repository.playersSaved)+len(repository.rankSaved) != 0 {
		t.Errorf("saved %+v %+v %+v, want nothing", repository.teamsSaved, repository.playersSaved, repository.rankSaved)
	}
}

func TestFetchMatchStatistics_ClientErrorFailsTheStep(t *testing.T) {
	t.Parallel()

	boom := errors.New("boom")
	repository := &fakeStatisticRepository{missing: []football.Match{{MatchKey: football.MatchKey{MatchID: 1}, IFESID: 10}}}
	client := &fakeStatisticClient{err: boom}
	season := football.Season{SeasonID: 1}

	for name, err := range map[string]error{
		"teams":   NewFetchMatchTeamStatistics(client, repository).Execute(t.Context(), season),
		"players": NewFetchMatchPlayerStatistics(client, repository).Execute(t.Context(), season),
		"ranking": NewFetchMatchPowerRanking(client, repository).Execute(t.Context(), season),
	} {
		if !errors.Is(err, boom) {
			t.Errorf("%s err = %v, want %v", name, err, boom)
		}
	}
}

func TestFetchMatchStatistics_DelayStopsWithTheContext(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	// Two matches: the first request is not paced, the second waits and sees the
	// cancelled context.
	repository := &fakeStatisticRepository{missing: []football.Match{
		{MatchKey: football.MatchKey{MatchID: 1}, IFESID: 10},
		{MatchKey: football.MatchKey{MatchID: 2}, IFESID: 20},
	}}

	err := NewFetchMatchTeamStatistics(&fakeStatisticClient{}, repository).WithDelay(time.Hour).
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
