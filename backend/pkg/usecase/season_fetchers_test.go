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
		championID *uint
		stats      football.CompetitionStats
	}

	fakeSeasonSummaryRepository struct {
		hosts    []uint
		champion []uint
		stats    []football.SeasonStats
	}

	fakeStandingClient struct {
		standings map[uint][]football.Standing
		asked     []uint
	}

	fakeStandingRepository struct {
		stages []football.Stage
		saved  []football.Standing
	}

	fakeTopScorerClient struct {
		scorers []football.TopScorer
	}

	fakeTopScorerRepository struct {
		saved []football.TopScorer
	}

	fakeTopAttemptClient struct {
		attempts []football.TopAttempt
	}

	fakeTopAttemptRepository struct {
		saved []football.TopAttempt
	}

	fakeTopCardClient struct {
		cards []football.TopCard
	}

	fakeTopCardRepository struct {
		saved []football.TopCard
	}

	fakeTopSaverClient struct {
		savers []football.TopSaver
	}

	fakeTopSaverRepository struct {
		saved []football.TopSaver
	}
)

func (f fakeSeasonSummaryClient) GetSeasonChampionID(_ context.Context, _ uint) (*uint, error) {
	return f.championID, nil
}

func (f fakeSeasonSummaryClient) GetStatsByCompetitionID(_ context.Context, _ uint) (football.CompetitionStats, error) {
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

func (f *fakeStandingClient) GetStandings(_ context.Context, _, stageID uint) ([]football.Standing, error) {
	f.asked = append(f.asked, stageID)
	return f.standings[stageID], nil
}

func (f *fakeStandingRepository) ListStagesBySeasonID(_ context.Context, _ uint) ([]football.Stage, error) {
	return f.stages, nil
}

func (f *fakeStandingRepository) SaveStandings(_ context.Context, standings []football.Standing) error {
	f.saved = append(f.saved, standings...)
	return nil
}

func (f fakeTopScorerClient) GetTopScorers(_ context.Context, _ uint) ([]football.TopScorer, error) {
	return f.scorers, nil
}

func (f *fakeTopScorerRepository) SaveTopScorers(_ context.Context, scorers []football.TopScorer) error {
	f.saved = append(f.saved, scorers...)
	return nil
}

func (f fakeTopAttemptClient) GetTopAttempts(_ context.Context, _ uint) ([]football.TopAttempt, error) {
	return f.attempts, nil
}

func (f *fakeTopAttemptRepository) SaveTopAttempts(_ context.Context, attempts []football.TopAttempt) error {
	f.saved = append(f.saved, attempts...)
	return nil
}

func (f fakeTopCardClient) GetTopCards(_ context.Context, _ uint) ([]football.TopCard, error) {
	return f.cards, nil
}

func (f *fakeTopCardRepository) SaveTopCards(_ context.Context, cards []football.TopCard) error {
	f.saved = append(f.saved, cards...)
	return nil
}

func (f fakeTopSaverClient) GetTopSavers(_ context.Context, _ uint) ([]football.TopSaver, error) {
	return f.savers, nil
}

func (f *fakeTopSaverRepository) SaveTopSavers(_ context.Context, savers []football.TopSaver) error {
	f.saved = append(f.saved, savers...)
	return nil
}

func TestFetchSeasonSummary_Execute(t *testing.T) {
	t.Parallel()

	season := football.Season{SeasonID: 255711, CompetitionID: 17, HostTeams: []uint{43834}}
	stats := football.CompetitionStats{SeasonStats: []football.SeasonStats{{SeasonID: 1}, {SeasonID: 255711, GoalsScored: 172}}}

	t.Run("saves hosts, champion and the season's own statistics", func(t *testing.T) {
		t.Parallel()

		c := fakeSeasonSummaryClient{championID: new(uint(43922)), stats: stats}
		r := &fakeSeasonSummaryRepository{}

		if err := NewFetchSeasonSummary(c, r).Execute(t.Context(), season); err != nil {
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

		if err := NewFetchSeasonSummary(fakeSeasonSummaryClient{stats: stats}, r).Execute(t.Context(), season); err != nil {
			t.Fatal(err)
		}

		if len(r.champion) != 0 {
			t.Errorf("champion = %v, want none", r.champion)
		}
	})

	t.Run("fails when FIFA has no statistics for the season", func(t *testing.T) {
		t.Parallel()

		err := NewFetchSeasonSummary(fakeSeasonSummaryClient{}, &fakeSeasonSummaryRepository{}).Execute(t.Context(), season)
		if !errors.Is(err, football.ErrRecordNotFound) {
			t.Errorf("err = %v, want ErrRecordNotFound", err)
		}
	})
}

func TestFetchStandings_Execute(t *testing.T) {
	t.Parallel()

	c := &fakeStandingClient{
		standings: map[uint][]football.Standing{
			1: {{StageID: 1, TeamID: 10}},
			3: {{StageID: 3, TeamID: 30}},
		},
	}
	r := &fakeStandingRepository{
		stages: []football.Stage{
			{StageID: 1, Type: football.GroupStage},
			{StageID: 2, Type: football.Knockout},
			{StageID: 3, Type: football.League},
		},
	}

	if err := NewFetchStandings(c, r).Execute(t.Context(), football.Season{SeasonID: 255711}); err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(c.asked, []uint{1, 3}) {
		t.Errorf("tables asked for stages %v, want the group and league stages only", c.asked)
	}

	if len(r.saved) != 2 || r.saved[0].TeamID != 10 || r.saved[1].TeamID != 30 {
		t.Errorf("saved = %+v, want teams 10 and 30", r.saved)
	}
}

func TestFetchStandings_Execute_DropsUndecidedTeams(t *testing.T) {
	t.Parallel()

	c := &fakeStandingClient{
		standings: map[uint][]football.Standing{
			1: {{StageID: 1, TeamID: 0}, {StageID: 1, TeamID: 10}},
		},
	}
	r := &fakeStandingRepository{stages: []football.Stage{{StageID: 1, Type: football.GroupStage}}}

	if err := NewFetchStandings(c, r).Execute(t.Context(), football.Season{SeasonID: 289120}); err != nil {
		t.Fatal(err)
	}

	if len(r.saved) != 1 || r.saved[0].TeamID != 10 {
		t.Errorf("saved = %+v, want only team 10 (team 0 is a playoff placeholder)", r.saved)
	}
}

func TestFetchTopScorers_Execute(t *testing.T) {
	t.Parallel()

	scorer := football.TopScorer{PlayerRanking: football.PlayerRanking{PlayerID: 11}, Goals: 8}
	r := &fakeTopScorerRepository{}

	// FIFA lists every player of the tournament, scorers or not.
	c := fakeTopScorerClient{scorers: []football.TopScorer{scorer, {PlayerRanking: football.PlayerRanking{PlayerID: 12}, Goals: 0}}}
	if err := NewFetchTopScorers(c, r).Execute(t.Context(), football.Season{SeasonID: 255711}); err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(r.saved, []football.TopScorer{scorer}) {
		t.Errorf("saved = %+v, want only the player who scored", r.saved)
	}
}

func TestFetchTopAttempts_Execute(t *testing.T) {
	t.Parallel()

	attempt := football.TopAttempt{PlayerRanking: football.PlayerRanking{PlayerID: 10}, Attempts: 32}
	r := &fakeTopAttemptRepository{}

	c := fakeTopAttemptClient{attempts: []football.TopAttempt{attempt, {PlayerRanking: football.PlayerRanking{PlayerID: 12}, Attempts: 0}}}
	if err := NewFetchTopAttempts(c, r).Execute(t.Context(), football.Season{SeasonID: 255711}); err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(r.saved, []football.TopAttempt{attempt}) {
		t.Errorf("saved = %+v, want only players with attempts", r.saved)
	}
}

func TestFetchTopCards_Execute(t *testing.T) {
	t.Parallel()

	card := football.TopCard{PlayerRanking: football.PlayerRanking{PlayerID: 10}, RedCards: 1}
	r := &fakeTopCardRepository{}

	c := fakeTopCardClient{cards: []football.TopCard{card, {PlayerRanking: football.PlayerRanking{PlayerID: 12}}}}
	if err := NewFetchTopCards(c, r).Execute(t.Context(), football.Season{SeasonID: 255711}); err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(r.saved, []football.TopCard{card}) {
		t.Errorf("saved = %+v, want only players with cards", r.saved)
	}
}

func TestFetchTopSavers_Execute(t *testing.T) {
	t.Parallel()

	saver := football.TopSaver{PlayerRanking: football.PlayerRanking{PlayerID: 1}, Saves: 25, SavesRate: 83.3}
	r := &fakeTopSaverRepository{}

	c := fakeTopSaverClient{savers: []football.TopSaver{saver, {PlayerRanking: football.PlayerRanking{PlayerID: 2}, Saves: 0}}}
	if err := NewFetchTopSavers(c, r).Execute(t.Context(), football.Season{SeasonID: 255711}); err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(r.saved, []football.TopSaver{saver}) {
		t.Errorf("saved = %+v, want only goalkeepers with saves", r.saved)
	}
}
