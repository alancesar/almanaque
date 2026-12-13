package usecase

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"fifa-dataset/pkg/football"
)

type (
	fakeMatchClient struct {
		matches []football.Match
		err     error
	}

	fakeMatchRepository struct {
		saved   []football.Match
		failsOn uint
	}

	fakeMatchEventPublisher struct {
		published []football.Match
		fetched   []football.Season
		failsOn   uint
	}
)

func (f *fakeMatchClient) GetMatchesBySeasonID(_ context.Context, _ uint) ([]football.Match, error) {
	return f.matches, f.err
}

func (f *fakeMatchRepository) SaveMatches(_ context.Context, matches []football.Match) error {
	for _, m := range matches {
		if f.failsOn != 0 && m.MatchID == f.failsOn {
			return errors.New("save failed")
		}
	}

	f.saved = append(f.saved, matches...)
	return nil
}

func (f *fakeMatchEventPublisher) PublishMatchSaved(_ context.Context, match football.Match) error {
	if f.failsOn != 0 && match.MatchID == f.failsOn {
		return errors.New("publish failed")
	}

	f.published = append(f.published, match)
	return nil
}

func (f *fakeMatchEventPublisher) PublishMatchesFetched(_ context.Context, season football.Season) error {
	f.fetched = append(f.fetched, season)
	return nil
}

func TestFetchMatches_Execute(t *testing.T) {
	t.Parallel()

	season := football.Season{SeasonID: 285023, CompetitionID: 17}
	first := football.Match{MatchKey: football.MatchKey{MatchID: 1}}
	second := football.Match{MatchKey: football.MatchKey{MatchID: 2}}

	t.Run("saves and publishes every match in order", func(t *testing.T) {
		t.Parallel()

		c := &fakeMatchClient{matches: []football.Match{first, second}}
		r := &fakeMatchRepository{}
		p := &fakeMatchEventPublisher{}

		uc := NewFetchMatches(c, r, p)
		if err := uc.Execute(t.Context(), season); err != nil {
			t.Fatal(err)
		}

		if !reflect.DeepEqual(r.saved, []football.Match{first, second}) {
			t.Errorf("saved = %+v, want %+v", r.saved, []football.Match{first, second})
		}
		if !reflect.DeepEqual(p.published, []football.Match{first, second}) {
			t.Errorf("published = %+v, want %+v", p.published, []football.Match{first, second})
		}
		if !reflect.DeepEqual(p.fetched, []football.Season{season}) {
			t.Errorf("fetched = %+v, want the season once, after its matches", p.fetched)
		}
	})

	t.Run("stops and never publishes when save fails", func(t *testing.T) {
		t.Parallel()

		c := &fakeMatchClient{matches: []football.Match{first, second}}
		r := &fakeMatchRepository{failsOn: first.MatchID}
		p := &fakeMatchEventPublisher{}

		uc := NewFetchMatches(c, r, p)
		if err := uc.Execute(t.Context(), season); err == nil {
			t.Fatal("want error, got nil")
		}

		if len(p.published) != 0 || len(p.fetched) != 0 {
			t.Errorf("published = %+v, fetched = %+v, want none", p.published, p.fetched)
		}
		if len(r.saved) != 0 {
			t.Errorf("saved = %+v, want none", r.saved)
		}
	})

	t.Run("saves all matches before publishing, and stops the loop when publish fails", func(t *testing.T) {
		t.Parallel()

		c := &fakeMatchClient{matches: []football.Match{first, second}}
		r := &fakeMatchRepository{}
		p := &fakeMatchEventPublisher{failsOn: first.MatchID}

		uc := NewFetchMatches(c, r, p)
		if err := uc.Execute(t.Context(), season); err == nil {
			t.Fatal("want error, got nil")
		}

		if !reflect.DeepEqual(r.saved, []football.Match{first, second}) {
			t.Errorf("saved = %+v, want %+v", r.saved, []football.Match{first, second})
		}
		if len(p.published) != 0 {
			t.Errorf("published = %+v, want none", p.published)
		}
	})
}

func TestFetchMatches_Execute_SkipsMatchesWithoutDetails(t *testing.T) {
	t.Parallel()

	played := football.Match{MatchKey: football.MatchKey{MatchID: 1}, MatchStatus: football.MatchStatusPlayed}
	upcoming := football.Match{MatchKey: football.MatchKey{MatchID: 2}, MatchStatus: football.MatchStatusToBePlayed}
	live := football.Match{MatchKey: football.MatchKey{MatchID: 3}, MatchStatus: football.MatchStatusLive}

	r := &fakeMatchRepository{}
	p := &fakeMatchEventPublisher{}
	c := &fakeMatchClient{matches: []football.Match{played, upcoming, live}}

	if err := NewFetchMatches(c, r, p).Execute(t.Context(), football.Season{SeasonID: 289120}); err != nil {
		t.Fatal(err)
	}

	if len(r.saved) != 3 {
		t.Errorf("saved = %d matches, want all 3", len(r.saved))
	}

	if !reflect.DeepEqual(p.published, []football.Match{played}) {
		t.Errorf("published = %+v, want only the played match", p.published)
	}
}
