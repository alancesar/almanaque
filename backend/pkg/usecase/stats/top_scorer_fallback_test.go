package stats_test

import (
	"context"
	"reflect"
	"testing"

	"almanaque/pkg/apperr"
	"almanaque/pkg/football"
	"almanaque/pkg/usecase/player"
	"almanaque/pkg/usecase/stats"
)

type (
	fakePlayerFallbackClient struct {
		known map[uint]football.Player
		asked []uint
	}

	fakePlayerFallbackRepository struct {
		stored map[uint]bool
		order  *[]string
	}

	orderedTopScorerRepository struct {
		order *[]string
	}

	stubTopScorerClient struct {
		scorers []football.TopScorer
	}
)

func (f *fakePlayerFallbackClient) GetPlayer(_ context.Context, id uint) (football.Player, error) {
	f.asked = append(f.asked, id)

	p, ok := f.known[id]
	if !ok {
		return football.Player{}, apperr.ErrRecordNotFound
	}

	return p, nil
}

func (f *fakePlayerFallbackRepository) MissingPlayerIDs(_ context.Context, ids []uint) ([]uint, error) {
	var missing []uint

	for _, id := range ids {
		if !f.stored[id] {
			missing = append(missing, id)
		}
	}

	return missing, nil
}

func (f *fakePlayerFallbackRepository) SavePlayers(_ context.Context, _ []football.Player) error {
	if f.order != nil {
		*f.order = append(*f.order, "players")
	}

	return nil
}

func (o *orderedTopScorerRepository) SaveTopScorers(context.Context, []football.TopScorer) error {
	*o.order = append(*o.order, "top_scorers")

	return nil
}

func (s stubTopScorerClient) GetTopScorers(_ context.Context, _ uint) ([]football.TopScorer, error) {
	return s.scorers, nil
}

func TestFetchTopScorers_Execute_SavesMissingPlayersFirst(t *testing.T) {
	t.Parallel()

	var order []string

	fallbackClient := &fakePlayerFallbackClient{known: map[uint]football.Player{12: {PlayerID: 12}}}
	fallbackRepo := &fakePlayerFallbackRepository{stored: map[uint]bool{}, order: &order}
	scorers := &orderedTopScorerRepository{order: &order}

	c := stubTopScorerClient{scorers: []football.TopScorer{
		{PlayerRanking: football.PlayerRanking{PlayerID: 12}, Goals: 1},
		{PlayerRanking: football.PlayerRanking{PlayerID: 13}, Goals: 0},
	}}

	uc := stats.NewFetchTopScorers(c, scorers).WithPlayerFallback(player.NewEnsurePlayers(fallbackClient, fallbackRepo))
	if err := uc.Execute(t.Context(), football.Season{SeasonID: 285023}); err != nil {
		t.Fatal(err)
	}

	// Only the scorer is stored, so only he needs to exist as a player, and he
	// must be saved before the row that points at him.
	if !reflect.DeepEqual(fallbackClient.asked, []uint{12}) {
		t.Errorf("asked FIFA for %v, want [12]", fallbackClient.asked)
	}

	if !reflect.DeepEqual(order, []string{"players", "top_scorers"}) {
		t.Errorf("order = %v, want players before top_scorers", order)
	}
}
