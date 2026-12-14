package cache

import (
	"context"
	"errors"
	"maps"
	"reflect"
	"testing"
	"time"

	"almanaque/pkg/football"
)

type (
	memoryStore struct {
		data   map[string][]byte
		ttls   map[string]time.Duration
		getErr error
		setErr error
	}

	fakeIngestionRepository struct {
		IngestionRepository

		competitions map[uint]football.Competition
		cities       map[uint]football.City
		teams        map[uint]football.Team
		players      map[uint]football.Player
		stages       map[uint][]football.Stage
		matchDetails map[uint]bool

		getCompetitionCalls int
		getCityCalls        int
		getTeamCalls        int
		getPlayerCalls      int
		savePlayersCalls    int
		missingCalls        int
		missingAsked        []uint
		savedPlayers        []football.Player
		listStagesCalls     int
		hasDetailsCalls     int
	}
)

func newMemoryStore() *memoryStore {
	return &memoryStore{
		data: make(map[string][]byte),
		ttls: make(map[string]time.Duration),
	}
}

func (m *memoryStore) Get(_ context.Context, key string) ([]byte, bool, error) {
	if m.getErr != nil {
		return nil, false, m.getErr
	}

	v, ok := m.data[key]
	if !ok {
		return nil, false, nil
	}

	return v, true, nil
}

func (m *memoryStore) MGet(_ context.Context, keys []string) (map[string][]byte, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}

	out := make(map[string][]byte, len(keys))
	for _, k := range keys {
		if v, ok := m.data[k]; ok {
			out[k] = v
		}
	}

	return out, nil
}

func (m *memoryStore) Set(_ context.Context, key string, value []byte, ttl time.Duration) error {
	if m.setErr != nil {
		return m.setErr
	}

	m.data[key] = value
	m.ttls[key] = ttl

	return nil
}

func (m *memoryStore) SetMany(_ context.Context, entries map[string][]byte, ttl time.Duration) error {
	if m.setErr != nil {
		return m.setErr
	}

	maps.Copy(m.data, entries)
	for k := range entries {
		m.ttls[k] = ttl
	}

	return nil
}

func (f *fakeIngestionRepository) GetCompetitionByID(_ context.Context, id uint) (football.Competition, error) {
	f.getCompetitionCalls++

	c, ok := f.competitions[id]
	if !ok {
		return football.Competition{}, football.ErrRecordNotFound
	}

	return c, nil
}

func (f *fakeIngestionRepository) SaveCompetition(_ context.Context, c football.Competition) error {
	if f.competitions == nil {
		f.competitions = make(map[uint]football.Competition)
	}

	f.competitions[c.CompetitionID] = c

	return nil
}

func (f *fakeIngestionRepository) GetCityByID(_ context.Context, id uint) (football.City, error) {
	f.getCityCalls++

	c, ok := f.cities[id]
	if !ok {
		return football.City{}, football.ErrRecordNotFound
	}

	return c, nil
}

func (f *fakeIngestionRepository) SaveCity(_ context.Context, c football.City) error {
	if f.cities == nil {
		f.cities = make(map[uint]football.City)
	}

	f.cities[c.CityID] = c

	return nil
}

func (f *fakeIngestionRepository) GetTeamByID(_ context.Context, id uint) (football.Team, error) {
	f.getTeamCalls++

	team, ok := f.teams[id]
	if !ok {
		return football.Team{}, football.ErrRecordNotFound
	}

	return team, nil
}

func (f *fakeIngestionRepository) SaveTeam(_ context.Context, team football.Team) error {
	if f.teams == nil {
		f.teams = make(map[uint]football.Team)
	}

	f.teams[team.TeamID] = team

	return nil
}

func (f *fakeIngestionRepository) GetPlayerByID(_ context.Context, id uint) (football.Player, error) {
	f.getPlayerCalls++

	p, ok := f.players[id]
	if !ok {
		return football.Player{}, football.ErrRecordNotFound
	}

	return p, nil
}

func (f *fakeIngestionRepository) SavePlayer(_ context.Context, p football.Player) error {
	if f.players == nil {
		f.players = make(map[uint]football.Player)
	}

	f.players[p.PlayerID] = p

	return nil
}

func (f *fakeIngestionRepository) SavePlayers(_ context.Context, players []football.Player) error {
	f.savePlayersCalls++

	if f.players == nil {
		f.players = make(map[uint]football.Player)
	}

	for _, p := range players {
		f.players[p.PlayerID] = p
	}

	f.savedPlayers = append(f.savedPlayers, players...)

	return nil
}

func (f *fakeIngestionRepository) MissingPlayerIDs(_ context.Context, ids []uint) ([]uint, error) {
	f.missingCalls++
	f.missingAsked = append(f.missingAsked, ids...)

	var missing []uint

	for _, id := range ids {
		if _, ok := f.players[id]; !ok {
			missing = append(missing, id)
		}
	}

	return missing, nil
}

func (f *fakeIngestionRepository) ListStagesBySeasonID(_ context.Context, seasonID uint) ([]football.Stage, error) {
	f.listStagesCalls++

	return f.stages[seasonID], nil
}

func (f *fakeIngestionRepository) SaveStages(_ context.Context, stages []football.Stage) error {
	if f.stages == nil {
		f.stages = make(map[uint][]football.Stage)
	}

	for _, s := range stages {
		f.stages[s.SeasonID] = append(f.stages[s.SeasonID], s)
	}

	return nil
}

func (f *fakeIngestionRepository) HasMatchDetails(_ context.Context, matchID uint) (bool, error) {
	f.hasDetailsCalls++

	return f.matchDetails[matchID], nil
}

func (f *fakeIngestionRepository) SaveMatchDetails(_ context.Context, details football.MatchDetails) error {
	if f.matchDetails == nil {
		f.matchDetails = make(map[uint]bool)
	}

	f.matchDetails[details.MatchID] = true

	return nil
}

func TestCachedRepository_GetAndSaveEntities(t *testing.T) {
	t.Parallel()

	const ttl = 15 * time.Minute

	t.Run("city read-through and write-through", func(t *testing.T) {
		t.Parallel()

		store := newMemoryStore()
		next := &fakeIngestionRepository{}
		repo := NewCachedRepository(next, store, ttl)

		if _, err := repo.GetCityByID(t.Context(), 10); !errors.Is(err, football.ErrRecordNotFound) {
			t.Fatalf("err = %v, want ErrRecordNotFound", err)
		}

		city := football.City{CityID: 10, Name: "Rio", CountryCode: "BRA"}
		if err := repo.SaveCity(t.Context(), city); err != nil {
			t.Fatal(err)
		}

		got, err := repo.GetCityByID(t.Context(), 10)
		if err != nil {
			t.Fatal(err)
		}

		if got != city {
			t.Errorf("city = %+v, want %+v", got, city)
		}

		if next.getCityCalls != 1 {
			t.Errorf("getCityCalls = %d, want 1 (second read must hit Redis)", next.getCityCalls)
		}

		if store.ttls["ingest:city:10"] != ttl {
			t.Errorf("ttl = %v, want %v", store.ttls["ingest:city:10"], ttl)
		}
	})

	t.Run("team read-through caches Postgres hit", func(t *testing.T) {
		t.Parallel()

		store := newMemoryStore()
		team := football.Team{TeamID: 42, Name: "Brazil", CountryCode: "BRA"}
		next := &fakeIngestionRepository{teams: map[uint]football.Team{42: team}}
		repo := NewCachedRepository(next, store, ttl)

		for range 2 {
			got, err := repo.GetTeamByID(t.Context(), 42)
			if err != nil {
				t.Fatal(err)
			}

			if got != team {
				t.Errorf("team = %+v, want %+v", got, team)
			}
		}

		if next.getTeamCalls != 1 {
			t.Errorf("getTeamCalls = %d, want 1", next.getTeamCalls)
		}
	})

	t.Run("competition read-through caches Postgres hit", func(t *testing.T) {
		t.Parallel()

		store := newMemoryStore()
		comp := football.Competition{CompetitionID: 17, Name: "FIFA World Cup"}
		next := &fakeIngestionRepository{competitions: map[uint]football.Competition{17: comp}}
		repo := NewCachedRepository(next, store, ttl)

		for range 2 {
			got, err := repo.GetCompetitionByID(t.Context(), 17)
			if err != nil {
				t.Fatal(err)
			}

			if got != comp {
				t.Errorf("competition = %+v, want %+v", got, comp)
			}
		}

		if next.getCompetitionCalls != 1 {
			t.Errorf("getCompetitionCalls = %d, want 1", next.getCompetitionCalls)
		}
	})
}

func TestCachedRepository_Players(t *testing.T) {
	t.Parallel()

	const ttl = 30 * time.Minute

	store := newMemoryStore()
	next := &fakeIngestionRepository{}
	repo := NewCachedRepository(next, store, ttl)

	p1 := football.Player{PlayerID: 1, Name: "Pelé"}
	p2 := football.Player{PlayerID: 2, Name: "Messi"}
	p3 := football.Player{PlayerID: 3, Name: "Marta"}

	// First batch saves p1 and p2 (deduplicating p1) and caches both.
	if err := repo.SavePlayers(t.Context(), []football.Player{p1, p2, p1}); err != nil {
		t.Fatal(err)
	}

	if next.savePlayersCalls != 1 || len(next.savedPlayers) != 2 {
		t.Fatalf("first batch calls=%d saved=%+v, want 1 call with 2 players", next.savePlayersCalls, next.savedPlayers)
	}

	// Second batch includes cached p2 and new p3: only p3 reaches Postgres.
	if err := repo.SavePlayers(t.Context(), []football.Player{p2, p3}); err != nil {
		t.Fatal(err)
	}

	if next.savePlayersCalls != 2 || len(next.savedPlayers) != 3 || next.savedPlayers[2].PlayerID != 3 {
		t.Fatalf("second batch calls=%d saved=%+v, want only p3 sent to Postgres", next.savePlayersCalls, next.savedPlayers)
	}

	// Third batch with only cached players skips Postgres completely.
	if err := repo.SavePlayers(t.Context(), []football.Player{p1, p2, p3}); err != nil {
		t.Fatal(err)
	}

	if next.savePlayersCalls != 2 {
		t.Errorf("third batch calls=%d, want 2 (no Postgres call)", next.savePlayersCalls)
	}

	// GetPlayerByID hits Redis without touching Postgres.
	got, err := repo.GetPlayerByID(t.Context(), 2)
	if err != nil {
		t.Fatal(err)
	}

	if got != p2 || next.getPlayerCalls != 0 {
		t.Errorf("got=%+v getPlayerCalls=%d, want %+v with 0 Postgres calls", got, next.getPlayerCalls, p2)
	}
}

func TestCachedRepository_MissingPlayerIDs(t *testing.T) {
	t.Parallel()

	store := newMemoryStore()
	next := &fakeIngestionRepository{players: map[uint]football.Player{2: {PlayerID: 2}}}
	repo := NewCachedRepository(next, store, 30*time.Minute)

	// Player 1 is cached by a save; 2 is only in Postgres; 3 is nowhere.
	if err := repo.SavePlayers(t.Context(), []football.Player{{PlayerID: 1}}); err != nil {
		t.Fatal(err)
	}

	got, err := repo.MissingPlayerIDs(t.Context(), []uint{1, 2, 3})
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(got, []uint{3}) {
		t.Errorf("missing = %v, want [3]", got)
	}

	// Postgres is asked only about the ones Redis does not know.
	if !reflect.DeepEqual(next.missingAsked, []uint{2, 3}) {
		t.Errorf("Postgres asked about %v, want [2 3]", next.missingAsked)
	}

	// All cached: no Postgres call at all.
	before := next.missingCalls

	got, err = repo.MissingPlayerIDs(t.Context(), []uint{1})
	if err != nil || len(got) != 0 || next.missingCalls != before {
		t.Errorf("all cached: got=%v err=%v calls=%d, want none missing and no Postgres call", got, err, next.missingCalls-before)
	}
}

func TestCachedRepository_MissingPlayerIDs_FailOpen(t *testing.T) {
	t.Parallel()

	store := newMemoryStore()
	store.getErr = errors.New("redis down")

	next := &fakeIngestionRepository{players: map[uint]football.Player{1: {PlayerID: 1}}}
	repo := NewCachedRepository(next, store, 30*time.Minute)

	got, err := repo.MissingPlayerIDs(t.Context(), []uint{1, 2})
	if err != nil || !reflect.DeepEqual(got, []uint{2}) {
		t.Errorf("got=%v err=%v, want [2] straight from Postgres", got, err)
	}
}

func TestCachedRepository_StagesAndMatchDetails(t *testing.T) {
	t.Parallel()

	const ttl = 30 * time.Minute

	t.Run("SaveStages warms ListStagesBySeasonID", func(t *testing.T) {
		t.Parallel()

		store := newMemoryStore()
		next := &fakeIngestionRepository{}
		repo := NewCachedRepository(next, store, ttl)

		stages := []football.Stage{
			{StageID: 1, SeasonID: 255711, Name: "Group Stage", Type: football.GroupStage},
			{StageID: 2, SeasonID: 255711, Name: "Final", Type: football.Knockout},
		}
		if err := repo.SaveStages(t.Context(), stages); err != nil {
			t.Fatal(err)
		}

		got, err := repo.ListStagesBySeasonID(t.Context(), 255711)
		if err != nil {
			t.Fatal(err)
		}

		if !reflect.DeepEqual(got, stages) || next.listStagesCalls != 0 {
			t.Errorf("got=%+v calls=%d, want %+v with 0 Postgres calls", got, next.listStagesCalls, stages)
		}
	})

	t.Run("HasMatchDetails caches only positive hits", func(t *testing.T) {
		t.Parallel()

		store := newMemoryStore()
		next := &fakeIngestionRepository{}
		repo := NewCachedRepository(next, store, ttl)

		exists, err := repo.HasMatchDetails(t.Context(), 99)
		if err != nil || exists {
			t.Fatalf("first check = (%v, %v), want (false, nil)", exists, err)
		}

		if err := repo.SaveMatchDetails(t.Context(), football.MatchDetails{MatchKey: football.MatchKey{MatchID: 99}}); err != nil {
			t.Fatal(err)
		}

		exists, err = repo.HasMatchDetails(t.Context(), 99)
		if err != nil || !exists {
			t.Fatalf("second check = (%v, %v), want (true, nil)", exists, err)
		}

		if next.hasDetailsCalls != 1 {
			t.Errorf("hasDetailsCalls = %d, want 1 (positive hit must come from Redis)", next.hasDetailsCalls)
		}
	})

	t.Run("fail-open on Redis errors", func(t *testing.T) {
		t.Parallel()

		store := newMemoryStore()
		store.getErr = errors.New("redis down")
		store.setErr = errors.New("redis down")

		team := football.Team{TeamID: 7, Name: "Uruguay"}
		next := &fakeIngestionRepository{teams: map[uint]football.Team{7: team}}
		repo := NewCachedRepository(next, store, ttl)

		got, err := repo.GetTeamByID(t.Context(), 7)
		if err != nil || got != team {
			t.Fatalf("got = (%+v, %v), want (%+v, nil)", got, err, team)
		}

		if err := repo.SavePlayers(t.Context(), []football.Player{{PlayerID: 5, Name: "Forlan"}}); err != nil {
			t.Fatalf("SavePlayers failed on Redis error: %v", err)
		}

		if next.savePlayersCalls != 1 {
			t.Errorf("savePlayersCalls = %d, want 1", next.savePlayersCalls)
		}
	})
}
