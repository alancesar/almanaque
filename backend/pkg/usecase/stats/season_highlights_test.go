package stats_test

import (
	"context"
	"errors"
	"testing"

	"almanaque/pkg/apperr"
	"almanaque/pkg/football"
	"almanaque/pkg/usecase/stats"
)

type (
	fakeHighlights struct {
		teams   []football.TeamStatRankingEntry
		power   []football.SeasonPowerRankingEntry
		limit   uint
		err     error
		hitRepo bool
	}
)

func (f *fakeHighlights) ListSeasonTeamStatRanking(context.Context, uint, football.TeamStatMetric) ([]football.TeamStatRankingEntry, error) {
	f.hitRepo = true

	return f.teams, f.err
}

func (f *fakeHighlights) ListSeasonPowerRanking(_ context.Context, _ uint, _ string, limit uint) ([]football.SeasonPowerRankingEntry, error) {
	f.hitRepo, f.limit = true, limit

	return f.power, f.err
}

func TestListSeasonTeamRanking_Execute(t *testing.T) {
	t.Parallel()

	t.Run("ranks the teams on the metric", func(t *testing.T) {
		t.Parallel()

		repo := &fakeHighlights{teams: []football.TeamStatRankingEntry{
			{Team: football.Team{TeamID: 1}, MatchesPlayed: 2, Value: 3},
			{Team: football.Team{TeamID: 2}, MatchesPlayed: 2, Value: 5},
		}}

		got, err := stats.NewListSeasonTeamRanking(repo).Execute(t.Context(), 285023, "xg")
		if err != nil {
			t.Fatal(err)
		}

		if got.Metric != "xg" || !got.PerMatch || len(got.Entries) != 2 || got.Entries[0].Team.TeamID != 2 {
			t.Fatalf("ranking = %+v", got)
		}
	})

	t.Run("rejects an unknown metric without reading", func(t *testing.T) {
		t.Parallel()

		repo := &fakeHighlights{}

		_, err := stats.NewListSeasonTeamRanking(repo).Execute(t.Context(), 285023, "aura")
		if !errors.Is(err, apperr.ErrInvalidInput) || repo.hitRepo {
			t.Fatalf("err = %v, hitRepo = %v", err, repo.hitRepo)
		}
	})
}

func TestListSeasonPowerRanking_Execute(t *testing.T) {
	t.Parallel()

	t.Run("defaults to attacking and answers an empty list", func(t *testing.T) {
		t.Parallel()

		repo := &fakeHighlights{}

		got, err := stats.NewListSeasonPowerRanking(repo).Execute(t.Context(), 255711, "")
		if err != nil {
			t.Fatal(err)
		}

		if got.Category != football.PowerRankingAttacking || got.Entries == nil || len(got.Entries) != 0 || repo.limit != 10 {
			t.Fatalf("ranking = %+v, limit = %d", got, repo.limit)
		}
	})

	t.Run("rejects an unknown category", func(t *testing.T) {
		t.Parallel()

		repo := &fakeHighlights{}

		_, err := stats.NewListSeasonPowerRanking(repo).Execute(t.Context(), 285023, "aura")
		if !errors.Is(err, apperr.ErrInvalidInput) || repo.hitRepo {
			t.Fatalf("err = %v, hitRepo = %v", err, repo.hitRepo)
		}
	})
}
