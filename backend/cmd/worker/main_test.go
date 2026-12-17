package main

import (
	"context"
	"maps"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"almanaque/internal/cache"
	"almanaque/internal/fifa"
	"almanaque/pkg/usecase"
)

var (
	_ usecase.BackfillClient      = backfillClient{}
	_ usecase.StadiumClient       = stadiumClient{}
	_ usecase.SquadClient         = teamCachedClient{}
	_ usecase.QualifiedTeamClient = teamCachedClient{}
	_ usecase.CoachClient         = teamCachedClient{}
	_ usecase.SeasonSummaryClient = seasonSummaryClient{}
)

type (
	memoryCacheStore struct {
		mu   sync.Mutex
		data map[string][]byte
	}
)

func newMemoryCacheStore() *memoryCacheStore {
	return &memoryCacheStore{data: make(map[string][]byte)}
}

func (s *memoryCacheStore) Get(_ context.Context, key string) ([]byte, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	v, ok := s.data[key]

	return v, ok, nil
}

func (s *memoryCacheStore) MGet(_ context.Context, keys []string) (map[string][]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	out := make(map[string][]byte, len(keys))
	for _, k := range keys {
		if v, ok := s.data[k]; ok {
			out[k] = v
		}
	}

	return out, nil
}

func (s *memoryCacheStore) Set(_ context.Context, key string, value []byte, _ time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data[key] = value

	return nil
}

func (s *memoryCacheStore) SetMany(_ context.Context, entries map[string][]byte, _ time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	maps.Copy(s.data, entries)

	return nil
}

func TestEmbeddedClients_SelectorPrecedence(t *testing.T) {
	t.Parallel()

	var (
		mu   sync.Mutex
		hits = make(map[string]int)
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits[r.URL.Path]++
		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"IdSeason":"255711"}`))
	}))
	t.Cleanup(srv.Close)

	fifaClient := fifa.NewClient(srv.URL, srv.Client().Transport)
	store := newMemoryCacheStore()
	uncached := uncachedClient{Client: fifaClient}

	statsCache := cache.NewCachedStatsClient(fifaClient, store, cacheTTL)

	bf := backfillClient{
		uncachedClient:             uncached,
		CachedCountriesClient:      cache.NewCachedCountriesClient(fifaClient, store, cacheTTL),
		CachedConfederationsClient: cache.NewCachedConfederationsClient(fifaClient, store, cacheTTL),
		CachedStatsClient:          statsCache,
	}

	st := stadiumClient{
		uncachedClient:   uncached,
		CachedCityClient: cache.NewCachedCityClient(fifaClient, store, cacheTTL),
	}

	tm := teamCachedClient{
		uncachedClient:   uncached,
		CachedTeamClient: cache.NewCachedTeamClient(fifaClient, store, cacheTTL),
	}

	ss := seasonSummaryClient{
		uncachedClient:    uncached,
		CachedStatsClient: statsCache,
	}

	ctx := t.Context()

	// Each call runs twice: cached methods must hit the server once; uncached
	// methods promoted from uncachedClient must hit the server twice.
	for range 2 {
		assertNoErr(t, "GetCountries", func() error { _, err := bf.GetCountries(ctx); return err })
		assertNoErr(t, "GetConfederations", func() error { _, err := bf.GetConfederations(ctx); return err })
		assertNoErr(t, "GetStatsByCompetitionID (backfill)", func() error { _, err := bf.GetStatsByCompetitionID(ctx, 17); return err })
		assertNoErr(t, "GetCompetition", func() error { _, err := bf.GetCompetition(ctx, 17); return err })
		assertNoErr(t, "GetSeason", func() error { _, err := bf.GetSeason(ctx, 255711); return err })

		assertNoErr(t, "GetCity", func() error { _, err := st.GetCity(ctx, 100); return err })
		assertNoErr(t, "GetStadiumsBySeasonID", func() error { _, err := st.GetStadiumsBySeasonID(ctx, 255711); return err })

		assertNoErr(t, "GetTeam", func() error { _, err := tm.GetTeam(ctx, 43922); return err })
		assertNoErr(t, "GetSquads", func() error { _, err := tm.GetSquads(ctx, 17, 255711); return err })
		assertNoErr(t, "GetQualifiedTeams", func() error { _, err := tm.GetQualifiedTeams(ctx, 255711); return err })
		assertNoErr(t, "GetCoaches", func() error { _, err := tm.GetCoaches(ctx, 255711); return err })

		assertNoErr(t, "GetStatsByCompetitionID (summary)", func() error { _, err := ss.GetStatsByCompetitionID(ctx, 17); return err })
		assertNoErr(t, "GetSeasonChampionID", func() error { _, err := ss.GetSeasonChampionID(ctx, 255711); return err })
	}

	wantHits := map[string]int{
		// Cached (depth-1 decorators win selector resolution; shared statsCache
		// serves both Backfill and FetchSeasonSummary from 1 upstream call).
		"/countries":                            1,
		"/confederations":                       1,
		"/competitionstatistics/competition/17": 1,
		"/cities/id/100":                        1,
		"/teams/43922":                          1,

		// Uncached (depth-2 *fifa.Client promoted without caching).
		"/competitions/17":              2,
		"/seasons/255711":               2,
		"/stadiums/season/255711":       2,
		"/teams/squads/all/17/255711":   2,
		"/teamsqualified/season/255711": 2,
		"/coaches/season/255711":        2,
		"/seasonbracket/season/255711":  2,
	}

	for path, want := range wantHits {
		if got := hits[path]; got != want {
			t.Errorf("upstream hits for %s = %d, want %d", path, got, want)
		}
	}
}

func assertNoErr(t *testing.T, name string, fn func() error) {
	t.Helper()

	if err := fn(); err != nil {
		t.Fatalf("%s: unexpected error: %v", name, err)
	}
}
