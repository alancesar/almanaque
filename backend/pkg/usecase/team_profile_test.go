package usecase_test

import (
	"context"
	"errors"
	"testing"

	"almanaque/pkg/football"
	"almanaque/pkg/usecase"
)

type (
	fakeTeamStats struct {
		raw     map[string][]football.TeamStatRankingEntry
		metrics []football.TeamStatMetric
		err     error
	}
)

func (f *fakeTeamStats) ListSeasonTeamStats(_ context.Context, _ uint, metrics []football.TeamStatMetric) (map[string][]football.TeamStatRankingEntry, error) {
	f.metrics = metrics

	return f.raw, f.err
}

func TestListSeasonTeamProfiles_Execute(t *testing.T) {
	t.Parallel()

	t.Run("reads only the profile metrics and ranks each team on them", func(t *testing.T) {
		t.Parallel()

		repo := &fakeTeamStats{raw: map[string][]football.TeamStatRankingEntry{
			"xg": {
				{Team: football.Team{TeamID: 1}, MatchesPlayed: 2, Value: 3},
				{Team: football.Team{TeamID: 2}, MatchesPlayed: 2, Value: 5},
			},
			"possession": {{Team: football.Team{TeamID: 1}, MatchesPlayed: 2, Value: 55}},
		}}

		got, err := usecase.NewListSeasonTeamProfiles(repo).Execute(t.Context(), 285023)
		if err != nil {
			t.Fatal(err)
		}

		for _, m := range repo.metrics {
			if m.Group == "" {
				t.Errorf("read the ranking-only metric %q", m.Key)
			}
		}

		if len(got) != 2 || got[0].Team.TeamID != 1 || got[1].Team.TeamID != 2 {
			t.Fatalf("profiles = %+v, want teams 1 and 2 in id order", got)
		}

		// Team 1 has xg (rank 2 of 2) and possession (rank 1 of 1), in display order.
		want := []football.TeamProfileMetric{
			{Key: "xg", Group: football.TeamStatGroupThreat, Unit: football.UnitCount, PerMatch: true, Value: 1.5, Total: 3, Rank: 2, Of: 2},
			{Key: "possession", Group: football.TeamStatGroupThreat, Unit: football.UnitPercent, Value: 55, Rank: 1, Of: 1},
		}

		if len(got[0].Metrics) != len(want) {
			t.Fatalf("team 1 metrics = %+v, want %d", got[0].Metrics, len(want))
		}

		for i, w := range want {
			if got[0].Metrics[i] != w {
				t.Errorf("team 1 metric %d = %+v, want %+v", i, got[0].Metrics[i], w)
			}
		}
	})

	t.Run("answers an empty list for an edition with no statistics", func(t *testing.T) {
		t.Parallel()

		got, err := usecase.NewListSeasonTeamProfiles(&fakeTeamStats{}).Execute(t.Context(), 255711)
		if err != nil || got == nil || len(got) != 0 {
			t.Fatalf("profiles = %#v, err = %v, want an empty non-nil list", got, err)
		}
	})

	t.Run("passes a repository error through", func(t *testing.T) {
		t.Parallel()

		boom := errors.New("boom")

		_, err := usecase.NewListSeasonTeamProfiles(&fakeTeamStats{err: boom}).Execute(t.Context(), 1)
		if !errors.Is(err, boom) {
			t.Fatalf("err = %v, want %v", err, boom)
		}
	})
}
