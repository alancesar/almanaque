package player

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"almanaque/pkg/apperr"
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

func (f *fakePlayerFallbackRepository) SavePlayers(_ context.Context, players []football.Player) error {
	f.saved = append(f.saved, players...)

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
	if !errors.Is(err, apperr.ErrRecordNotFound) {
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
