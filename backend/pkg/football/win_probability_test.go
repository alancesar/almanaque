package football_test

import (
	"math"
	"testing"

	"fifa-dataset/pkg/football"
)

func TestWinProbability(t *testing.T) {
	t.Parallel()

	t.Run("evenly matched sides are symmetric with the draw as the least likely", func(t *testing.T) {
		t.Parallel()

		p := football.WinProbability(1500, 1500)
		if math.Abs(p.Home-p.Away) > 1e-12 {
			t.Errorf("home %v != away %v", p.Home, p.Away)
		}

		if p.Draw >= p.Home {
			t.Errorf("draw %v should be below a win %v", p.Draw, p.Home)
		}
	})

	t.Run("swapping the sides swaps the odds", func(t *testing.T) {
		t.Parallel()

		a, b := football.WinProbability(1900, 1600), football.WinProbability(1600, 1900)
		if math.Abs(a.Home-b.Away) > 1e-12 || math.Abs(a.Away-b.Home) > 1e-12 || math.Abs(a.Draw-b.Draw) > 1e-12 {
			t.Errorf("a = %+v, b = %+v", a, b)
		}
	})

	t.Run("always adds up to one and stays in range", func(t *testing.T) {
		t.Parallel()

		for _, diff := range []float64{-3000, -600, -50, 0, 50, 600, 3000} {
			p := football.WinProbability(1500+diff, 1500)
			if sum := p.Home + p.Draw + p.Away; math.Abs(sum-1) > 1e-9 {
				t.Errorf("diff %v: sum = %v", diff, sum)
			}

			for _, v := range []float64{p.Home, p.Draw, p.Away} {
				if v < 0 || v > 1 || math.IsNaN(v) {
					t.Errorf("diff %v: %+v out of range", diff, p)
				}
			}
		}
	})

	t.Run("a bigger lead makes the favourite likelier and a draw less so", func(t *testing.T) {
		t.Parallel()

		prev := football.WinProbability(1500, 1500)

		for _, diff := range []float64{100, 250, 450, 700} {
			p := football.WinProbability(1500+diff, 1500)
			if p.Home <= prev.Home || p.Draw >= prev.Draw {
				t.Errorf("diff %v: %+v after %+v", diff, p, prev)
			}

			prev = p
		}
	})
}
