package match

import (
	"context"
	"errors"
	"math"
	"testing"

	"almanaque/pkg/apperr"
	"almanaque/pkg/football"
)

type (
	fakeProbabilityReader struct {
		seasons map[uint]bool
		matches []football.MatchProbability
	}
)

func (f fakeProbabilityReader) GetSeasonByID(_ context.Context, seasonID uint) (football.Season, error) {
	if !f.seasons[seasonID] {
		return football.Season{}, apperr.ErrRecordNotFound
	}

	return football.Season{SeasonID: seasonID}, nil
}

func (f fakeProbabilityReader) ListUpcomingMatchRankings(context.Context, uint) ([]football.MatchProbability, error) {
	return f.matches, nil
}

func TestListMatchProbabilities(t *testing.T) {
	t.Parallel()

	reader := fakeProbabilityReader{
		seasons: map[uint]bool{9: true},
		matches: []football.MatchProbability{
			{MatchID: 1, HomePoints: 2000, AwayPoints: 1500},
			{MatchID: 2, HomePoints: 1700, AwayPoints: 1700},
		},
	}

	got, err := NewListMatchProbabilities(reader).Execute(t.Context(), 9)
	if err != nil || len(got) != 2 {
		t.Fatalf("got = %+v, err = %v", got, err)
	}

	if got[0].Home <= got[0].Away {
		t.Errorf("favourite = %+v, want the stronger home side ahead", got[0].Probability)
	}

	if sum := got[1].Home + got[1].Draw + got[1].Away; math.Abs(sum-1) > 1e-9 || math.Abs(got[1].Home-got[1].Away) > 1e-9 {
		t.Errorf("even match = %+v", got[1].Probability)
	}

	if _, err := NewListMatchProbabilities(reader).Execute(t.Context(), 8); !errors.Is(err, apperr.ErrRecordNotFound) {
		t.Errorf("unknown season error = %v, want ErrRecordNotFound", err)
	}
}
