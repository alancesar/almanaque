package cache

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"almanaque/pkg/football"
)

type (
	fakeIngestionClient struct {
		IngestionClient

		stats          football.CompetitionStats
		countries      []football.Country
		confederations []football.Confederation
		team           football.Team
		city           football.City
		timeline       football.MatchTimeline
		player         football.Player
		playerErr      error

		statsCalls          int
		countriesCalls      int
		confederationsCalls int
		teamCalls           int
		cityCalls           int
		timelineCalls       int
		playerCalls         int
	}
)

func (f *fakeIngestionClient) GetStatsByCompetitionID(_ context.Context, _ uint) (football.CompetitionStats, error) {
	f.statsCalls++
	return f.stats, nil
}

func (f *fakeIngestionClient) GetCountries(_ context.Context) ([]football.Country, error) {
	f.countriesCalls++
	return f.countries, nil
}

func (f *fakeIngestionClient) GetConfederations(_ context.Context) ([]football.Confederation, error) {
	f.confederationsCalls++
	return f.confederations, nil
}

func (f *fakeIngestionClient) GetTeam(_ context.Context, _ uint) (football.Team, error) {
	f.teamCalls++
	return f.team, nil
}

func (f *fakeIngestionClient) GetCity(_ context.Context, _ uint) (football.City, error) {
	f.cityCalls++
	return f.city, nil
}

func (f *fakeIngestionClient) GetMatchTimeline(_ context.Context, _ uint) (football.MatchTimeline, error) {
	f.timelineCalls++
	return f.timeline, nil
}

func (f *fakeIngestionClient) GetPlayer(_ context.Context, _ uint) (football.Player, error) {
	f.playerCalls++
	return f.player, f.playerErr
}

func TestCachedClient_Player(t *testing.T) {
	t.Parallel()

	client, next := makeCachedClientFixture()
	next.player = football.Player{PlayerID: 58666, Name: "Fryedryk SZERFKE"}

	for range 3 {
		got, err := client.GetPlayer(t.Context(), 58666)
		if err != nil || got != next.player {
			t.Fatalf("player = (%+v, %v), want %+v", got, err, next.player)
		}
	}

	if next.playerCalls != 1 {
		t.Errorf("playerCalls = %d, want 1", next.playerCalls)
	}
}

func TestCachedClient_Player_NotFoundIsNotCached(t *testing.T) {
	t.Parallel()

	client, next := makeCachedClientFixture()
	next.playerErr = football.ErrRecordNotFound

	for range 2 {
		if _, err := client.GetPlayer(t.Context(), 1); !errors.Is(err, football.ErrRecordNotFound) {
			t.Fatalf("err = %v, want ErrRecordNotFound", err)
		}
	}

	if next.playerCalls != 2 {
		t.Errorf("playerCalls = %d, want 2 (an unknown player is asked again)", next.playerCalls)
	}
}

func TestCachedClient_CompetitionStats(t *testing.T) {
	t.Parallel()

	client, next := makeCachedClientFixture()

	for range 3 {
		got, err := client.GetStatsByCompetitionID(t.Context(), 17)
		if err != nil || !reflect.DeepEqual(got, next.stats) {
			t.Fatalf("stats = (%+v, %v), want %+v", got, err, next.stats)
		}
	}

	if next.statsCalls != 1 {
		t.Errorf("statsCalls = %d, want 1", next.statsCalls)
	}
}

func TestCachedClient_ReferenceData(t *testing.T) {
	t.Parallel()

	client, next := makeCachedClientFixture()

	for range 3 {
		gotCountries, err := client.GetCountries(t.Context())
		if err != nil || !reflect.DeepEqual(gotCountries, next.countries) {
			t.Fatalf("countries = (%+v, %v), want %+v", gotCountries, err, next.countries)
		}

		gotConfs, err := client.GetConfederations(t.Context())
		if err != nil || !reflect.DeepEqual(gotConfs, next.confederations) {
			t.Fatalf("confederations = (%+v, %v), want %+v", gotConfs, err, next.confederations)
		}
	}

	if next.countriesCalls != 1 || next.confederationsCalls != 1 {
		t.Errorf("calls = countries:%d confs:%d, want both 1", next.countriesCalls, next.confederationsCalls)
	}
}

func TestCachedClient_EntityAndTimeline(t *testing.T) {
	t.Parallel()

	client, next := makeCachedClientFixture()

	for range 3 {
		gotTeam, err := client.GetTeam(t.Context(), 43922)
		if err != nil || gotTeam != next.team {
			t.Fatalf("team = (%+v, %v), want %+v", gotTeam, err, next.team)
		}

		gotCity, err := client.GetCity(t.Context(), 100)
		if err != nil || gotCity != next.city {
			t.Fatalf("city = (%+v, %v), want %+v", gotCity, err, next.city)
		}

		gotTimeline, err := client.GetMatchTimeline(t.Context(), 400128145)
		if err != nil || !reflect.DeepEqual(gotTimeline, next.timeline) {
			t.Fatalf("timeline = (%+v, %v), want %+v", gotTimeline, err, next.timeline)
		}
	}

	if next.teamCalls != 1 || next.cityCalls != 1 || next.timelineCalls != 1 {
		t.Errorf("calls = team:%d city:%d timeline:%d, want all 1", next.teamCalls, next.cityCalls, next.timelineCalls)
	}
}

func TestCachedClient_FailOpen(t *testing.T) {
	t.Parallel()

	store := newMemoryStore()
	store.getErr = errors.New("redis unavailable")
	store.setErr = errors.New("redis unavailable")

	next := &fakeIngestionClient{
		stats: football.CompetitionStats{CompetitionID: 17},
	}
	client := NewCachedClient(next, store, 30*time.Minute)

	got, err := client.GetStatsByCompetitionID(t.Context(), 17)
	if err != nil || got.CompetitionID != 17 {
		t.Fatalf("got = (%+v, %v), want competition 17", got, err)
	}

	if next.statsCalls != 1 {
		t.Errorf("statsCalls = %d, want 1", next.statsCalls)
	}
}

func makeCachedClientFixture() (*CachedClient, *fakeIngestionClient) {
	next := &fakeIngestionClient{
		stats:          football.CompetitionStats{CompetitionID: 17, SeasonStats: []football.SeasonStats{{SeasonID: 255711, GoalsScored: 172}}},
		countries:      []football.Country{{CountryCode: "BRA", Name: "Brazil"}},
		confederations: []football.Confederation{{ConfederationCode: "CONMEBOL", Name: "CONMEBOL"}},
		team:           football.Team{TeamID: 43922, Name: "Argentina"},
		city:           football.City{CityID: 100, Name: "Doha"},
		timeline:       football.MatchTimeline{MatchKey: football.MatchKey{MatchID: 400128145}},
	}

	return NewCachedClient(next, newMemoryStore(), 30*time.Minute), next
}
