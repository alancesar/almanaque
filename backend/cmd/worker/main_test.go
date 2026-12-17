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
	"almanaque/pkg/football"
	"almanaque/pkg/usecase/admin"
	"almanaque/pkg/usecase/match"
	"almanaque/pkg/usecase/player"
	"almanaque/pkg/usecase/season"
	"almanaque/pkg/usecase/stadium"
	"almanaque/pkg/usecase/team"
)

var (
	_ admin.BackfillClient       = backfillClient{}
	_ stadium.Client             = stadiumClient{}
	_ team.SquadClient           = teamCachedClient{}
	_ season.QualifiedTeamClient = teamCachedClient{}
	_ team.CoachClient           = teamCachedClient{}
	_ season.SummaryClient       = seasonSummaryClient{}

	_ admin.BackfillRepository       = backfillRepository{}
	_ stadium.Repository             = stadiumRepository{}
	_ team.SquadRepository           = squadRepository{}
	_ season.QualifiedTeamRepository = teamCachedRepository{}
	_ team.CoachRepository           = teamCachedRepository{}
	_ season.StandingRepository      = standingRepository{}
	_ season.StageRepository         = (*cache.CachedSeasonStagesRepository)(nil)
	_ player.FallbackRepository      = (*cache.CachedPlayerRepository)(nil)
	_ match.DetailsRepository        = (*cache.CachedMatchDetailsRepository)(nil)
)

type (
	memoryCacheStore struct {
		mu   sync.Mutex
		data map[string][]byte
	}

	stubCompetitionRepository struct {
		getCalls  int
		saveCalls int
	}

	stubCityRepository struct {
		getCalls  int
		saveCalls int
	}

	stubTeamRepository struct {
		getCalls  int
		saveCalls int
	}

	stubPlayerRepository struct {
		getCalls         int
		saveCalls        int
		savePlayersCalls int
		missingCalls     int
	}

	stubSeasonStagesRepository struct {
		listCalls int
		saveCalls int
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

func (r *stubCompetitionRepository) GetCompetitionByID(_ context.Context, id uint) (football.Competition, error) {
	r.getCalls++

	return football.Competition{CompetitionID: id, Name: "FIFA World Cup"}, nil
}

func (r *stubCompetitionRepository) SaveCompetition(_ context.Context, _ football.Competition) error {
	r.saveCalls++

	return nil
}

func (r *stubCityRepository) GetCityByID(_ context.Context, id uint) (football.City, error) {
	r.getCalls++

	return football.City{CityID: id, Name: "Rio"}, nil
}

func (r *stubCityRepository) SaveCity(_ context.Context, _ football.City) error {
	r.saveCalls++

	return nil
}

func (r *stubTeamRepository) GetTeamByID(_ context.Context, id uint) (football.Team, error) {
	r.getCalls++

	return football.Team{TeamID: id, Name: "Brazil"}, nil
}

func (r *stubTeamRepository) SaveTeam(_ context.Context, _ football.Team) error {
	r.saveCalls++

	return nil
}

func (r *stubPlayerRepository) GetPlayerByID(_ context.Context, id uint) (football.Player, error) {
	r.getCalls++

	return football.Player{PlayerID: id, Name: "Pelé"}, nil
}

func (r *stubPlayerRepository) SavePlayer(_ context.Context, _ football.Player) error {
	r.saveCalls++

	return nil
}

func (r *stubPlayerRepository) SavePlayers(_ context.Context, _ []football.Player) error {
	r.savePlayersCalls++

	return nil
}

func (r *stubPlayerRepository) MissingPlayerIDs(_ context.Context, ids []uint) ([]uint, error) {
	r.missingCalls++

	return ids, nil
}

func (r *stubSeasonStagesRepository) ListStagesBySeasonID(_ context.Context, seasonID uint) ([]football.Stage, error) {
	r.listCalls++

	return []football.Stage{{StageID: 1, SeasonID: seasonID, Name: "Group Stage"}}, nil
}

func (r *stubSeasonStagesRepository) SaveStages(_ context.Context, _ []football.Stage) error {
	r.saveCalls++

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

func TestEmbeddedRepositories_SelectorPrecedence(t *testing.T) {
	t.Parallel()

	// Depth-2 *database.Postgres is nil on purpose: if any cached method failed
	// to shadow uncachedRepository, calling it would panic on the nil receiver
	// instead of routing through the depth-1 cache decorator.
	var uncachedRepo uncachedRepository

	store := newMemoryCacheStore()
	compStub := &stubCompetitionRepository{}
	cityStub := &stubCityRepository{}
	teamStub := &stubTeamRepository{}
	playerStub := &stubPlayerRepository{}
	stagesStub := &stubSeasonStagesRepository{}

	teamCache := cache.NewCachedTeamRepository(teamStub, store, cacheTTL)
	playerCache := cache.NewCachedPlayerRepository(playerStub, store, cacheTTL)
	stagesCache := cache.NewCachedSeasonStagesRepository(stagesStub, store, cacheTTL)

	bf := backfillRepository{
		uncachedRepository:          uncachedRepo,
		CachedCompetitionRepository: cache.NewCachedCompetitionRepository(compStub, store, cacheTTL),
	}
	stad := stadiumRepository{
		uncachedRepository:   uncachedRepo,
		CachedCityRepository: cache.NewCachedCityRepository(cityStub, store, cacheTTL),
	}
	sq := squadRepository{
		uncachedRepository:     uncachedRepo,
		CachedPlayerRepository: playerCache,
		CachedTeamRepository:   teamCache,
	}
	tm := teamCachedRepository{
		uncachedRepository:   uncachedRepo,
		CachedTeamRepository: teamCache,
	}
	std := standingRepository{
		uncachedRepository:           uncachedRepo,
		CachedSeasonStagesRepository: stagesCache,
	}

	ctx := t.Context()

	// Each read runs twice: depth-1 decorators must handle both calls and hit
	// the underlying stub only once. Shared decorators (teamCache, playerCache,
	// stagesCache) serve across wrappers from a single Redis entry.
	for range 2 {
		assertNoErr(t, "GetCompetitionByID", func() error { _, err := bf.GetCompetitionByID(ctx, 17); return err })
		assertNoErr(t, "GetCityByID", func() error { _, err := stad.GetCityByID(ctx, 100); return err })
		assertNoErr(t, "GetTeamByID (squad)", func() error { _, err := sq.GetTeamByID(ctx, 43922); return err })
		assertNoErr(t, "GetTeamByID (team)", func() error { _, err := tm.GetTeamByID(ctx, 43922); return err })
		assertNoErr(t, "SavePlayers (squad)", func() error {
			return sq.SavePlayers(ctx, []football.Player{{PlayerID: 1, Name: "Pelé"}})
		})
		assertNoErr(t, "ListStagesBySeasonID", func() error { _, err := std.ListStagesBySeasonID(ctx, 255711); return err })
	}

	// Write-through via Save* on wrappers must warm Redis for subsequent reads.
	assertNoErr(t, "SaveCompetition", func() error {
		return bf.SaveCompetition(ctx, football.Competition{CompetitionID: 18, Name: "Women's World Cup"})
	})
	assertNoErr(t, "GetCompetitionByID after Save", func() error { _, err := bf.GetCompetitionByID(ctx, 18); return err })

	assertNoErr(t, "SaveCity", func() error {
		return stad.SaveCity(ctx, football.City{CityID: 101, Name: "Doha"})
	})
	assertNoErr(t, "GetCityByID after Save", func() error { _, err := stad.GetCityByID(ctx, 101); return err })

	assertNoErr(t, "SaveTeam", func() error {
		return tm.SaveTeam(ctx, football.Team{TeamID: 43923, Name: "Argentina"})
	})
	assertNoErr(t, "GetTeamByID after Save", func() error { _, err := sq.GetTeamByID(ctx, 43923); return err })

	assertNoErr(t, "SaveStages", func() error {
		return stagesCache.SaveStages(ctx, []football.Stage{{StageID: 2, SeasonID: 285023, Name: "Group Stage"}})
	})
	assertNoErr(t, "ListStagesBySeasonID after SaveStages", func() error {
		_, err := std.ListStagesBySeasonID(ctx, 285023)
		return err
	})

	assertNoErr(t, "MissingPlayerIDs after SavePlayers", func() error {
		_, err := playerCache.MissingPlayerIDs(ctx, []uint{1})
		return err
	})

	if compStub.getCalls != 1 || compStub.saveCalls != 1 {
		t.Errorf("competition stub calls = (get:%d, save:%d), want (1, 1)", compStub.getCalls, compStub.saveCalls)
	}

	if cityStub.getCalls != 1 || cityStub.saveCalls != 1 {
		t.Errorf("city stub calls = (get:%d, save:%d), want (1, 1)", cityStub.getCalls, cityStub.saveCalls)
	}

	if teamStub.getCalls != 1 || teamStub.saveCalls != 1 {
		t.Errorf("team stub calls = (get:%d, save:%d), want (1, 1)", teamStub.getCalls, teamStub.saveCalls)
	}

	if playerStub.savePlayersCalls != 1 || playerStub.missingCalls != 0 {
		t.Errorf("player stub calls = (savePlayers:%d, missing:%d), want (1, 0)", playerStub.savePlayersCalls, playerStub.missingCalls)
	}

	if stagesStub.listCalls != 1 || stagesStub.saveCalls != 1 {
		t.Errorf("stages stub calls = (list:%d, save:%d), want (1, 1)", stagesStub.listCalls, stagesStub.saveCalls)
	}
}

func assertNoErr(t *testing.T, name string, fn func() error) {
	t.Helper()

	if err := fn(); err != nil {
		t.Fatalf("%s: unexpected error: %v", name, err)
	}
}
