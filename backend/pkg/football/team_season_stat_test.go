package football_test

import (
	"testing"

	"fifa-dataset/pkg/football"
)

func TestParseTeamStatMetric(t *testing.T) {
	t.Parallel()

	for _, m := range football.TeamStatMetrics() {
		if got, ok := football.ParseTeamStatMetric(m.Key); !ok || got.Key != m.Key {
			t.Errorf("ParseTeamStatMetric(%q) = %+v, %v", m.Key, got, ok)
		}
	}

	if _, ok := football.ParseTeamStatMetric("aura"); ok {
		t.Error("ParseTeamStatMetric accepted an unknown key")
	}
}

func TestTeamStatMetric_Rank(t *testing.T) {
	t.Parallel()

	entry := func(teamID uint, matches uint, value float64) football.TeamStatRankingEntry {
		return football.TeamStatRankingEntry{Team: football.Team{TeamID: teamID}, MatchesPlayed: matches, Value: value}
	}

	tests := []struct {
		name    string
		metric  string
		raw     []football.TeamStatRankingEntry
		wantIDs []uint
		wantVal []float64
	}{
		{
			"averages a per-match metric and orders best first",
			"xg", []football.TeamStatRankingEntry{entry(1, 4, 8), entry(2, 2, 5), entry(3, 0, 9), entry(4, 3, 0)},
			[]uint{2, 1}, []float64{2.5, 2},
		},
		{
			"converts the distance to kilometers per match",
			"distance", []football.TeamStatRankingEntry{entry(1, 2, 220000)},
			[]uint{1}, []float64{110},
		},
		{
			"keeps the possession percentage as FIFA sends it",
			"possession", []football.TeamStatRankingEntry{entry(1, 0, 40), entry(2, 0, 60)},
			[]uint{2, 1}, []float64{60, 40},
		},
		{
			"puts the fewest goals conceded first and keeps a clean sheet",
			"goals-conceded", []football.TeamStatRankingEntry{entry(1, 4, 6), entry(2, 4, 0), entry(3, 2, 2)},
			[]uint{2, 3, 1}, []float64{0, 1, 1.5},
		},
		{
			"breaks a tie by team id",
			"possession", []football.TeamStatRankingEntry{entry(9, 0, 50), entry(3, 0, 50)},
			[]uint{3, 9}, []float64{50, 50},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			metric, ok := football.ParseTeamStatMetric(tt.metric)
			if !ok {
				t.Fatalf("metric %q not found", tt.metric)
			}

			got := metric.Rank(tt.raw)
			if len(got) != len(tt.wantIDs) {
				t.Fatalf("len = %d, want %d: %+v", len(got), len(tt.wantIDs), got)
			}

			for i, e := range got {
				if e.Team.TeamID != tt.wantIDs[i] || e.Value != tt.wantVal[i] || e.Rank != uint(i+1) {
					t.Errorf("entry %d = %+v, want team %d value %v rank %d", i, e, tt.wantIDs[i], tt.wantVal[i], i+1)
				}
			}
		})
	}
}
