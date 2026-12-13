package football_test

import (
	"math"
	"testing"

	"fifa-dataset/pkg/football"
)

func TestParseStatMetric(t *testing.T) {
	t.Parallel()

	for _, m := range football.StatMetrics() {
		got, ok := football.ParseStatMetric(m.Key)
		if !ok || got.Key != m.Key {
			t.Errorf("ParseStatMetric(%q) = %+v, %v", m.Key, got, ok)
		}
	}

	if _, ok := football.ParseStatMetric("aura"); ok {
		t.Error("an unknown key must not parse")
	}
}

func TestStatMetric_FromFIFA_ConvertsOnlyTheDistance(t *testing.T) {
	t.Parallel()

	distance, _ := football.ParseStatMetric("distance")
	speed, _ := football.ParseStatMetric("top-speed")

	if got := distance.FromFIFA(42953.19); math.Abs(got-42.95319) > 1e-9 {
		t.Errorf("distance = %v, want km", got)
	}

	if got := speed.FromFIFA(27.6); got != 27.6 {
		t.Errorf("top speed = %v, want it unchanged", got)
	}
}

func TestPer90Statistics(t *testing.T) {
	t.Parallel()

	stats := []football.Statistic{
		{Name: football.StatXG, Value: 2},
		{Name: football.StatTopSpeed, Value: 35},
		{Name: football.StatGoalkeeperSavesShort, Value: 9},
		{Name: "SomethingNew", Value: 4},
	}

	got := football.Per90Statistics(stats, 45)
	want := map[string]float64{football.StatXG: 4, football.StatGoalkeeperSavesShort: 18}

	if len(got) != len(want) {
		t.Fatalf("got %v, want only the counting metrics %v", got, want)
	}

	for _, s := range got {
		if w, ok := want[s.Name]; !ok || s.Value != w {
			t.Errorf("%s = %v, want %v", s.Name, s.Value, w)
		}
	}

	if football.Per90Statistics(stats, 0) != nil {
		t.Error("no minutes must give no per-90 values")
	}
}
