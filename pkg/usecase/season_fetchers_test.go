package usecase

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"fifa-dataset/pkg/football"
)

type (
	fakeSeasonSummaryClient struct {
		season     football.Season
		championID *uint
		stats      football.CompetitionStats
	}

	fakeSeasonSummaryRepository struct {
		hosts    []uint
		champion []uint
		stats    []football.SeasonStats
	}

	fakeStandingClient struct {
		stages    []football.Stage
		standings map[uint][]football.Standing
		asked     []uint
	}

	fakeStandingRepository struct {
		saved []football.Standing
	}

	fakeTopScorerClient struct {
		scorers []football.TopScorer
	}

	fakeTopScorerRepository struct {
		saved []football.TopScorer
	}
)

func (f fakeSeasonSummaryClient) GetSeason(uint) (football.Season, error) {
	return f.season, nil
}

func (f fakeSeasonSummaryClient) GetSeasonChampionID(uint) (*uint, error) {
	return f.championID, nil
}

func (f fakeSeasonSummaryClient) GetStatsByCompetitionID(uint) (football.CompetitionStats, error) {
	return f.stats, nil
}

func (f *fakeSeasonSummaryRepository) SaveSeasonHostTeams(_ context.Context, _ uint, teamIDs []uint) error {
	f.hosts = append(f.hosts, teamIDs...)
	return nil
}

func (f *fakeSeasonSummaryRepository) SaveSeasonChampion(_ context.Context, _, teamID uint) error {
	f.champion = append(f.champion, teamID)
	return nil
}

func (f *fakeSeasonSummaryRepository) SaveSeasonStats(_ context.Context, stats football.SeasonStats) error {
	f.stats = append(f.stats, stats)
	return nil
}

func (f *fakeStandingClient) GetStagesBySeasonID(uint) ([]football.Stage, error) {
	return f.stages, nil
}

func (f *fakeStandingClient) GetStandings(_, stageID uint) ([]football.Standing, error) {
	f.asked = append(f.asked, stageID)
	return f.standings[stageID], nil
}

func (f *fakeStandingRepository) SaveStandings(_ context.Context, standings []football.Standing) error {
	f.saved = append(f.saved, standings...)
	return nil
}

func (f fakeTopScorerClient) GetTopScorers(uint) ([]football.TopScorer, error) {
	return f.scorers, nil
}

func (f *fakeTopScorerRepository) SaveTopScorers(_ context.Context, scorers []football.TopScorer) error {
	f.saved = append(f.saved, scorers...)
	return nil
}

func TestFetchSeasonSummary_Execute(t *testing.T) {
	t.Parallel()

	season := football.Season{SeasonID: 255711, CompetitionID: 17}
	stats := football.CompetitionStats{SeasonStats: []football.SeasonStats{{SeasonID: 1}, {SeasonID: 255711, GoalsScored: 172}}}

	t.Run("saves hosts, champion and the season's own statistics", func(t *testing.T) {
		t.Parallel()

		c := fakeSeasonSummaryClient{season: football.Season{HostTeams: []uint{43834}}, championID: new(uint(43922)), stats: stats}
		r := &fakeSeasonSummaryRepository{}

		if err := NewFetchSeasonSummary(c, r).Execute(context.Background(), season); err != nil {
			t.Fatal(err)
		}

		if !reflect.DeepEqual(r.hosts, []uint{43834}) || !reflect.DeepEqual(r.champion, []uint{43922}) {
			t.Errorf("hosts = %v, champion = %v, want [43834] and [43922]", r.hosts, r.champion)
		}

		if len(r.stats) != 1 || r.stats[0].GoalsScored != 172 {
			t.Errorf("stats = %+v, want only season 255711's", r.stats)
		}
	})

	t.Run("saves no champion while FIFA names none", func(t *testing.T) {
		t.Parallel()

		r := &fakeSeasonSummaryRepository{}

		if err := NewFetchSeasonSummary(fakeSeasonSummaryClient{stats: stats}, r).Execute(context.Background(), season); err != nil {
			t.Fatal(err)
		}

		if len(r.champion) != 0 {
			t.Errorf("champion = %v, want none", r.champion)
		}
	})

	t.Run("fails when FIFA has no statistics for the season", func(t *testing.T) {
		t.Parallel()

		err := NewFetchSeasonSummary(fakeSeasonSummaryClient{}, &fakeSeasonSummaryRepository{}).Execute(context.Background(), season)
		if !errors.Is(err, football.ErrRecordNotFound) {
			t.Errorf("err = %v, want ErrRecordNotFound", err)
		}
	})
}

func TestFetchStandings_Execute(t *testing.T) {
	t.Parallel()

	c := &fakeStandingClient{
		stages: []football.Stage{
			{StageID: 1, Type: football.GroupStage},
			{StageID: 2, Type: football.Knockout},
			{StageID: 3, Type: football.League},
		},
		standings: map[uint][]football.Standing{
			1: {{StageID: 1, TeamID: 10}},
			3: {{StageID: 3, TeamID: 30}},
		},
	}
	r := &fakeStandingRepository{}

	if err := NewFetchStandings(c, r).Execute(context.Background(), football.Season{SeasonID: 255711}); err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(c.asked, []uint{1, 3}) {
		t.Errorf("tables asked for stages %v, want the group and league stages only", c.asked)
	}

	if len(r.saved) != 2 || r.saved[0].TeamID != 10 || r.saved[1].TeamID != 30 {
		t.Errorf("saved = %+v, want teams 10 and 30", r.saved)
	}
}

func TestFetchTopScorers_Execute(t *testing.T) {
	t.Parallel()

	scorer := football.TopScorer{PlayerID: 11, Goals: 8}
	r := &fakeTopScorerRepository{}

	// FIFA lists every player of the tournament, scorers or not.
	c := fakeTopScorerClient{scorers: []football.TopScorer{scorer, {PlayerID: 12, Goals: 0}}}
	if err := NewFetchTopScorers(c, r).Execute(context.Background(), football.Season{SeasonID: 255711}); err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(r.saved, []football.TopScorer{scorer}) {
		t.Errorf("saved = %+v, want only the player who scored", r.saved)
	}
}
