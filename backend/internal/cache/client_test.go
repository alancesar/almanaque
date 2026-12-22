package cache

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"almanaque/pkg/apperr"
	"almanaque/pkg/football"
)

const (
	testClientCacheTTL = 30 * time.Minute
)

type (
	fakeInternationalClient struct {
		matches []football.InternationalMatch
		err     error
		asked   [][2]uint
	}

	fakeStatsClient struct {
		stats football.CompetitionStats
		err   error
		calls int
	}

	fakeCountriesClient struct {
		countries []football.Country
		err       error
		calls     int
	}

	fakeConfederationsClient struct {
		confederations []football.Confederation
		err            error
		calls          int
	}

	fakeTeamClient struct {
		team  football.Team
		err   error
		calls int
	}

	fakeCityClient struct {
		city  football.City
		err   error
		calls int
	}

	fakePlayerClient struct {
		player football.Player
		err    error
		calls  int
	}

	fakeMatchTimelineClient struct {
		timeline football.MatchTimeline
		err      error
		calls    int
	}
)

func (f *fakeInternationalClient) GetInternationalMatches(_ context.Context, teamAID, teamBID uint) ([]football.InternationalMatch, error) {
	f.asked = append(f.asked, [2]uint{teamAID, teamBID})

	return f.matches, f.err
}

func (f *fakeStatsClient) GetStatsByCompetitionID(_ context.Context, _ uint) (football.CompetitionStats, error) {
	f.calls++
	return f.stats, f.err
}

func (f *fakeCountriesClient) GetCountries(_ context.Context) ([]football.Country, error) {
	f.calls++
	return f.countries, f.err
}

func (f *fakeConfederationsClient) GetConfederations(_ context.Context) ([]football.Confederation, error) {
	f.calls++
	return f.confederations, f.err
}

func (f *fakeTeamClient) GetTeam(_ context.Context, _ uint) (football.Team, error) {
	f.calls++
	return f.team, f.err
}

func (f *fakeCityClient) GetCity(_ context.Context, _ uint) (football.City, error) {
	f.calls++
	return f.city, f.err
}

func (f *fakePlayerClient) GetPlayer(_ context.Context, _ uint) (football.Player, error) {
	f.calls++
	return f.player, f.err
}

func (f *fakeMatchTimelineClient) GetMatchTimeline(_ context.Context, _ uint) (football.MatchTimeline, error) {
	f.calls++
	return f.timeline, f.err
}

func TestCachedStatsClient(t *testing.T) {
	t.Parallel()

	store := newMemoryStore()
	next := &fakeStatsClient{
		stats: football.CompetitionStats{
			CompetitionID: 17,
			SeasonStats:   []football.SeasonStats{{SeasonID: 255711, GoalsScored: 172}},
		},
	}
	client := NewCachedStatsClient(next, store, testClientCacheTTL)

	for range 3 {
		got, err := client.GetStatsByCompetitionID(t.Context(), 17)
		if err != nil || !reflect.DeepEqual(got, next.stats) {
			t.Fatalf("stats = (%+v, %v), want %+v", got, err, next.stats)
		}
	}

	if next.calls != 1 {
		t.Errorf("calls = %d, want 1", next.calls)
	}

	if gotTTL := store.ttls["ingest:fifa:stats:17"]; gotTTL != testClientCacheTTL {
		t.Errorf("ttl for ingest:fifa:stats:17 = %v, want %v", gotTTL, testClientCacheTTL)
	}
}

func TestCachedStatsClient_FailOpen(t *testing.T) {
	t.Parallel()

	store := newMemoryStore()
	store.getErr = errors.New("redis unavailable")
	store.setErr = errors.New("redis unavailable")

	next := &fakeStatsClient{
		stats: football.CompetitionStats{CompetitionID: 17},
	}
	client := NewCachedStatsClient(next, store, testClientCacheTTL)

	got, err := client.GetStatsByCompetitionID(t.Context(), 17)
	if err != nil || got.CompetitionID != 17 {
		t.Fatalf("got = (%+v, %v), want competition 17", got, err)
	}

	if next.calls != 1 {
		t.Errorf("calls = %d, want 1", next.calls)
	}
}

func TestCachedCountriesClient(t *testing.T) {
	t.Parallel()

	store := newMemoryStore()
	next := &fakeCountriesClient{
		countries: []football.Country{{CountryCode: "BRA", Name: "Brazil"}},
	}
	client := NewCachedCountriesClient(next, store, testClientCacheTTL)

	for range 3 {
		got, err := client.GetCountries(t.Context())
		if err != nil || !reflect.DeepEqual(got, next.countries) {
			t.Fatalf("countries = (%+v, %v), want %+v", got, err, next.countries)
		}
	}

	if next.calls != 1 {
		t.Errorf("calls = %d, want 1", next.calls)
	}

	if gotTTL := store.ttls["ingest:fifa:countries"]; gotTTL != testClientCacheTTL {
		t.Errorf("ttl for ingest:fifa:countries = %v, want %v", gotTTL, testClientCacheTTL)
	}
}

func TestCachedConfederationsClient(t *testing.T) {
	t.Parallel()

	store := newMemoryStore()
	next := &fakeConfederationsClient{
		confederations: []football.Confederation{{ConfederationCode: "CONMEBOL", Name: "CONMEBOL"}},
	}
	client := NewCachedConfederationsClient(next, store, testClientCacheTTL)

	for range 3 {
		got, err := client.GetConfederations(t.Context())
		if err != nil || !reflect.DeepEqual(got, next.confederations) {
			t.Fatalf("confederations = (%+v, %v), want %+v", got, err, next.confederations)
		}
	}

	if next.calls != 1 {
		t.Errorf("calls = %d, want 1", next.calls)
	}

	if gotTTL := store.ttls["ingest:fifa:confederations"]; gotTTL != testClientCacheTTL {
		t.Errorf("ttl for ingest:fifa:confederations = %v, want %v", gotTTL, testClientCacheTTL)
	}
}

func TestCachedTeamClient(t *testing.T) {
	t.Parallel()

	store := newMemoryStore()
	next := &fakeTeamClient{
		team: football.Team{TeamID: 43922, Name: "Argentina"},
	}
	client := NewCachedTeamClient(next, store, testClientCacheTTL)

	for range 3 {
		got, err := client.GetTeam(t.Context(), 43922)
		if err != nil || got != next.team {
			t.Fatalf("team = (%+v, %v), want %+v", got, err, next.team)
		}
	}

	if next.calls != 1 {
		t.Errorf("calls = %d, want 1", next.calls)
	}

	if gotTTL := store.ttls["ingest:fifa:team:43922"]; gotTTL != testClientCacheTTL {
		t.Errorf("ttl for ingest:fifa:team:43922 = %v, want %v", gotTTL, testClientCacheTTL)
	}
}

func TestCachedCityClient(t *testing.T) {
	t.Parallel()

	store := newMemoryStore()
	next := &fakeCityClient{
		city: football.City{CityID: 100, Name: "Doha"},
	}
	client := NewCachedCityClient(next, store, testClientCacheTTL)

	for range 3 {
		got, err := client.GetCity(t.Context(), 100)
		if err != nil || got != next.city {
			t.Fatalf("city = (%+v, %v), want %+v", got, err, next.city)
		}
	}

	if next.calls != 1 {
		t.Errorf("calls = %d, want 1", next.calls)
	}

	if gotTTL := store.ttls["ingest:fifa:city:100"]; gotTTL != testClientCacheTTL {
		t.Errorf("ttl for ingest:fifa:city:100 = %v, want %v", gotTTL, testClientCacheTTL)
	}
}

func TestCachedPlayerClient(t *testing.T) {
	t.Parallel()

	store := newMemoryStore()
	next := &fakePlayerClient{
		player: football.Player{PlayerID: 58666, Name: "Fryedryk SZERFKE"},
	}
	client := NewCachedPlayerClient(next, store, testClientCacheTTL)

	for range 3 {
		got, err := client.GetPlayer(t.Context(), 58666)
		if err != nil || got != next.player {
			t.Fatalf("player = (%+v, %v), want %+v", got, err, next.player)
		}
	}

	if next.calls != 1 {
		t.Errorf("calls = %d, want 1", next.calls)
	}

	if gotTTL := store.ttls["ingest:fifa:player:58666"]; gotTTL != testClientCacheTTL {
		t.Errorf("ttl for ingest:fifa:player:58666 = %v, want %v", gotTTL, testClientCacheTTL)
	}
}

func TestCachedPlayerClient_NotFoundIsNotCached(t *testing.T) {
	t.Parallel()

	store := newMemoryStore()
	next := &fakePlayerClient{
		err: apperr.ErrRecordNotFound,
	}
	client := NewCachedPlayerClient(next, store, testClientCacheTTL)

	for range 2 {
		if _, err := client.GetPlayer(t.Context(), 1); !errors.Is(err, apperr.ErrRecordNotFound) {
			t.Fatalf("err = %v, want ErrRecordNotFound", err)
		}
	}

	if next.calls != 2 {
		t.Errorf("calls = %d, want 2 (an unknown player is asked again)", next.calls)
	}

	if _, cached := store.data["ingest:fifa:player:1"]; cached {
		t.Errorf("ingest:fifa:player:1 was cached, want absent")
	}
}

func TestCachedMatchTimelineClient(t *testing.T) {
	t.Parallel()

	store := newMemoryStore()
	next := &fakeMatchTimelineClient{
		timeline: football.MatchTimeline{MatchKey: football.MatchKey{MatchID: 400128145}},
	}
	client := NewCachedMatchTimelineClient(next, store, testClientCacheTTL)

	for range 3 {
		got, err := client.GetMatchTimeline(t.Context(), 400128145)
		if err != nil || !reflect.DeepEqual(got, next.timeline) {
			t.Fatalf("timeline = (%+v, %v), want %+v", got, err, next.timeline)
		}
	}

	if next.calls != 1 {
		t.Errorf("calls = %d, want 1", next.calls)
	}

	if gotTTL := store.ttls["ingest:fifa:timeline:400128145"]; gotTTL != testClientCacheTTL {
		t.Errorf("ttl for ingest:fifa:timeline:400128145 = %v, want %v", gotTTL, testClientCacheTTL)
	}
}

func TestCachedInternationalMatchesClient(t *testing.T) {
	t.Parallel()

	const key = "api:fifa:international:43922:43924"

	store := newMemoryStore()
	next := &fakeInternationalClient{err: errors.New("fifa down")}
	client := NewCachedInternationalMatchesClient(next, store, testClientCacheTTL)

	if _, err := client.GetInternationalMatches(t.Context(), 43924, 43922); !errors.Is(err, next.err) {
		t.Fatalf("err = %v, want %v", err, next.err)
	}

	next.err = nil
	next.matches = []football.InternationalMatch{{
		MatchID: new(uint(25)), Date: "1990-06-24",
		PenaltyShootout: &football.InternationalScore{Home: 1, Away: 2},
	}}

	// Either order is the same pair, and the failure above was not kept.
	for _, pair := range [][2]uint{{43924, 43922}, {43922, 43924}, {43924, 43922}} {
		got, err := client.GetInternationalMatches(t.Context(), pair[0], pair[1])
		if err != nil || !reflect.DeepEqual(got, next.matches) {
			t.Fatalf("matches = (%+v, %v), want %+v", got, err, next.matches)
		}
	}

	if want := [][2]uint{{43922, 43924}, {43922, 43924}}; !reflect.DeepEqual(next.asked, want) {
		t.Errorf("asked = %v, want %v", next.asked, want)
	}

	if store.ttls[key] != testClientCacheTTL {
		t.Errorf("ttl for %s = %v, want %v", key, store.ttls[key], testClientCacheTTL)
	}
}
