package stats

import (
	"context"
	"reflect"
	"testing"

	"almanaque/pkg/football"
)

type (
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
