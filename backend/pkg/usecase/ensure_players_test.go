package usecase

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"almanaque/pkg/football"
)

type (
	fakePlayerFallbackClient struct {
		known map[uint]football.Player
		asked []uint
	}

	fakePlayerFallbackRepository struct {
		stored map[uint]bool
		saved  []football.Player
		order  *[]string
	}

	orderedTopScorerRepository struct {
		order *[]string
	}
)

func (f *fakePlayerFallbackClient) GetPlayer(_ context.Context, id uint) (football.Player, error) {
	f.asked = append(f.asked, id)

	player, ok := f.known[id]
	if !ok {
		return football.Player{}, football.ErrRecordNotFound
	}

	return player, nil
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

func (f *fakePlayerFallbackRepository) SavePlayers(_ context.Context, players []football.Player) error {
	f.saved = append(f.saved, players...)

	if f.order != nil {
		*f.order = append(*f.order, "players")
	}

	return nil
}

func (o *orderedTopScorerRepository) SaveTopScorers(context.Context, []football.TopScorer) error {
	*o.order = append(*o.order, "top_scorers")

	return nil
}

func TestEnsurePlayers_Execute(t *testing.T) {
	t.Parallel()

	c := &fakePlayerFallbackClient{known: map[uint]football.Player{58666: {PlayerID: 58666, Name: "Fryedryk SZERFKE"}}}
	r := &fakePlayerFallbackRepository{stored: map[uint]bool{1: true}}

	if err := NewEnsurePlayers(c, r).Execute(t.Context(), []uint{1, 58666}); err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(c.asked, []uint{58666}) {
		t.Errorf("asked FIFA for %v, want only the missing 58666", c.asked)
	}

	if len(r.saved) != 1 || r.saved[0].PlayerID != 58666 {
		t.Errorf("saved = %+v, want player 58666", r.saved)
	}
}

func TestEnsurePlayers_Execute_NothingMissing(t *testing.T) {
	t.Parallel()

	c := &fakePlayerFallbackClient{}
	r := &fakePlayerFallbackRepository{stored: map[uint]bool{1: true, 2: true}}

	if err := NewEnsurePlayers(c, r).Execute(t.Context(), []uint{1, 2}); err != nil {
		t.Fatal(err)
	}

	if len(c.asked) != 0 || len(r.saved) != 0 {
		t.Errorf("asked %v saved %+v, want neither FIFA nor a save", c.asked, r.saved)
	}
}

func TestEnsurePlayers_Execute_UnknownToFIFA(t *testing.T) {
	t.Parallel()

	c := &fakePlayerFallbackClient{}
	r := &fakePlayerFallbackRepository{stored: map[uint]bool{}}

	err := NewEnsurePlayers(c, r).Execute(t.Context(), []uint{777})
	if !errors.Is(err, football.ErrRecordNotFound) {
		t.Fatalf("err = %v, want ErrRecordNotFound", err)
	}

	if len(r.saved) != 0 {
		t.Errorf("saved = %+v, want no placeholder row", r.saved)
	}
}

func TestEnsurePlayers_Execute_Nil(t *testing.T) {
	t.Parallel()

	var ensure *EnsurePlayers
	if err := ensure.Execute(t.Context(), []uint{1}); err != nil {
		t.Fatalf("nil EnsurePlayers: %v", err)
	}
}

func TestFetchTopScorers_Execute_SavesMissingPlayersFirst(t *testing.T) {
	t.Parallel()

	var order []string

	fallbackClient := &fakePlayerFallbackClient{known: map[uint]football.Player{12: {PlayerID: 12}}}
	fallbackRepo := &fakePlayerFallbackRepository{stored: map[uint]bool{}, order: &order}
	scorers := &orderedTopScorerRepository{order: &order}

	c := fakeTopScorerClient{scorers: []football.TopScorer{
		{PlayerRanking: football.PlayerRanking{PlayerID: 12}, Goals: 1},
		{PlayerRanking: football.PlayerRanking{PlayerID: 13}, Goals: 0},
	}}

	uc := NewFetchTopScorers(c, scorers).WithPlayerFallback(NewEnsurePlayers(fallbackClient, fallbackRepo))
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

func TestMatchDetailsPlayerIDs(t *testing.T) {
	t.Parallel()

	keeper, booked, on := uint(5), uint(6), uint(7)

	details := football.MatchDetails{
		HomeTeam: football.TeamSheet{
			Players:       []football.MatchPlayerDetails{{PlayerID: 1}},
			Goals:         []football.MatchGoalDetails{{PlayerID: 2, ConcededGoalkeeperID: &keeper}},
			Bookings:      []football.MatchBookingDetails{{PlayerID: &booked}, {}},
			Substitutions: []football.MatchSubstitutionDetails{{PlayerOffID: new(uint(3)), PlayerOnID: &on}, {PlayerOffID: new(uint(4))}},
		},
	}

	want := []uint{1, 2, 5, 6, 3, 7, 4}
	if got := matchDetailsPlayerIDs(details); !reflect.DeepEqual(got, want) {
		t.Errorf("ids = %v, want %v", got, want)
	}
}
