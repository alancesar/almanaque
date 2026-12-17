package cache

import (
	"context"
	"encoding/json"
	"time"

	"almanaque/pkg/football"
)

const (
	keyPrefixCompetition  = "ingest:competition:"
	keyPrefixCity         = "ingest:city:"
	keyPrefixTeam         = "ingest:team:"
	keyPrefixPlayer       = "ingest:player:"
	keyPrefixSeasonStages = "ingest:season_stages:"
	keyPrefixMatchDetails = "ingest:match_details:"

	presentMarker = "1"
)

type (
	// CompetitionRepository reads and persists competitions.
	CompetitionRepository interface {
		GetCompetitionByID(ctx context.Context, competitionID uint) (football.Competition, error)
		SaveCompetition(ctx context.Context, competition football.Competition) error
	}

	// CityRepository reads and persists cities.
	CityRepository interface {
		GetCityByID(ctx context.Context, cityID uint) (football.City, error)
		SaveCity(ctx context.Context, city football.City) error
	}

	// TeamRepository reads and persists teams.
	TeamRepository interface {
		GetTeamByID(ctx context.Context, teamID uint) (football.Team, error)
		SaveTeam(ctx context.Context, team football.Team) error
	}

	// PlayerRepository reads, persists, and checks existence of players.
	PlayerRepository interface {
		GetPlayerByID(ctx context.Context, playerID uint) (football.Player, error)
		SavePlayer(ctx context.Context, player football.Player) error
		SavePlayers(ctx context.Context, players []football.Player) error
		MissingPlayerIDs(ctx context.Context, ids []uint) ([]uint, error)
	}

	// SeasonStagesRepository lists and persists a season's stages.
	SeasonStagesRepository interface {
		ListStagesBySeasonID(ctx context.Context, seasonID uint) ([]football.Stage, error)
		SaveStages(ctx context.Context, stages []football.Stage) error
	}

	// MatchDetailsRepository checks existence of and persists match details.
	MatchDetailsRepository interface {
		HasMatchDetails(ctx context.Context, matchID uint) (bool, error)
		SaveMatchDetails(ctx context.Context, details football.MatchDetails) error
	}

	// CachedCompetitionRepository decorates a CompetitionRepository with a
	// short-lived Redis cache keyed by competition ID.
	CachedCompetitionRepository struct {
		next  CompetitionRepository
		store Store
		ttl   time.Duration
	}

	// CachedCityRepository decorates a CityRepository with a short-lived Redis
	// cache keyed by city ID.
	CachedCityRepository struct {
		next  CityRepository
		store Store
		ttl   time.Duration
	}

	// CachedTeamRepository decorates a TeamRepository with a short-lived Redis
	// cache keyed by team ID.
	CachedTeamRepository struct {
		next  TeamRepository
		store Store
		ttl   time.Duration
	}

	// CachedPlayerRepository decorates a PlayerRepository with a short-lived
	// Redis cache keyed by player ID.
	CachedPlayerRepository struct {
		next  PlayerRepository
		store Store
		ttl   time.Duration
	}

	// CachedSeasonStagesRepository decorates a SeasonStagesRepository with a
	// short-lived Redis cache keyed by season ID.
	CachedSeasonStagesRepository struct {
		next  SeasonStagesRepository
		store Store
		ttl   time.Duration
	}

	// CachedMatchDetailsRepository decorates a MatchDetailsRepository with a
	// short-lived Redis cache keyed by match ID.
	CachedMatchDetailsRepository struct {
		next  MatchDetailsRepository
		store Store
		ttl   time.Duration
	}
)

// NewCachedCompetitionRepository wraps next with a Redis cache using ttl for every entry.
func NewCachedCompetitionRepository(next CompetitionRepository, store Store, ttl time.Duration) *CachedCompetitionRepository {
	return &CachedCompetitionRepository{
		next:  next,
		store: store,
		ttl:   ttl,
	}
}

// NewCachedCityRepository wraps next with a Redis cache using ttl for every entry.
func NewCachedCityRepository(next CityRepository, store Store, ttl time.Duration) *CachedCityRepository {
	return &CachedCityRepository{
		next:  next,
		store: store,
		ttl:   ttl,
	}
}

// NewCachedTeamRepository wraps next with a Redis cache using ttl for every entry.
func NewCachedTeamRepository(next TeamRepository, store Store, ttl time.Duration) *CachedTeamRepository {
	return &CachedTeamRepository{
		next:  next,
		store: store,
		ttl:   ttl,
	}
}

// NewCachedPlayerRepository wraps next with a Redis cache using ttl for every entry.
func NewCachedPlayerRepository(next PlayerRepository, store Store, ttl time.Duration) *CachedPlayerRepository {
	return &CachedPlayerRepository{
		next:  next,
		store: store,
		ttl:   ttl,
	}
}

// NewCachedSeasonStagesRepository wraps next with a Redis cache using ttl for every entry.
func NewCachedSeasonStagesRepository(next SeasonStagesRepository, store Store, ttl time.Duration) *CachedSeasonStagesRepository {
	return &CachedSeasonStagesRepository{
		next:  next,
		store: store,
		ttl:   ttl,
	}
}

// NewCachedMatchDetailsRepository wraps next with a Redis cache using ttl for every entry.
func NewCachedMatchDetailsRepository(next MatchDetailsRepository, store Store, ttl time.Duration) *CachedMatchDetailsRepository {
	return &CachedMatchDetailsRepository{
		next:  next,
		store: store,
		ttl:   ttl,
	}
}

// GetCompetitionByID checks Redis before querying the underlying repository.
func (r CachedCompetitionRepository) GetCompetitionByID(ctx context.Context, competitionID uint) (football.Competition, error) {
	return cachedFetch(ctx, r.store, uintKey(keyPrefixCompetition, competitionID), r.ttl, func(ctx context.Context) (football.Competition, error) {
		return r.next.GetCompetitionByID(ctx, competitionID)
	})
}

// SaveCompetition persists the competition and warms its cache entry.
func (r CachedCompetitionRepository) SaveCompetition(ctx context.Context, competition football.Competition) error {
	if err := r.next.SaveCompetition(ctx, competition); err != nil {
		return err
	}

	setJSON(ctx, r.store, uintKey(keyPrefixCompetition, competition.CompetitionID), competition, r.ttl)

	return nil
}

// GetCityByID checks Redis before querying the underlying repository.
func (r CachedCityRepository) GetCityByID(ctx context.Context, cityID uint) (football.City, error) {
	return cachedFetch(ctx, r.store, uintKey(keyPrefixCity, cityID), r.ttl, func(ctx context.Context) (football.City, error) {
		return r.next.GetCityByID(ctx, cityID)
	})
}

// SaveCity persists the city and warms its cache entry.
func (r CachedCityRepository) SaveCity(ctx context.Context, city football.City) error {
	if err := r.next.SaveCity(ctx, city); err != nil {
		return err
	}

	setJSON(ctx, r.store, uintKey(keyPrefixCity, city.CityID), city, r.ttl)

	return nil
}

// GetTeamByID checks Redis before querying the underlying repository.
func (r CachedTeamRepository) GetTeamByID(ctx context.Context, teamID uint) (football.Team, error) {
	return cachedFetch(ctx, r.store, uintKey(keyPrefixTeam, teamID), r.ttl, func(ctx context.Context) (football.Team, error) {
		return r.next.GetTeamByID(ctx, teamID)
	})
}

// SaveTeam persists the team and warms its cache entry.
func (r CachedTeamRepository) SaveTeam(ctx context.Context, team football.Team) error {
	if err := r.next.SaveTeam(ctx, team); err != nil {
		return err
	}

	setJSON(ctx, r.store, uintKey(keyPrefixTeam, team.TeamID), team, r.ttl)

	return nil
}

// GetPlayerByID checks Redis before querying the underlying repository.
func (r CachedPlayerRepository) GetPlayerByID(ctx context.Context, playerID uint) (football.Player, error) {
	return cachedFetch(ctx, r.store, uintKey(keyPrefixPlayer, playerID), r.ttl, func(ctx context.Context) (football.Player, error) {
		return r.next.GetPlayerByID(ctx, playerID)
	})
}

// SavePlayer persists the player and warms its cache entry.
func (r CachedPlayerRepository) SavePlayer(ctx context.Context, player football.Player) error {
	if err := r.next.SavePlayer(ctx, player); err != nil {
		return err
	}

	setJSON(ctx, r.store, uintKey(keyPrefixPlayer, player.PlayerID), player, r.ttl)

	return nil
}

// SavePlayers filters out players already cached in Redis via a single MGet,
// persists only the uncached subset in bulk, and caches them with a pipeline.
func (r CachedPlayerRepository) SavePlayers(ctx context.Context, players []football.Player) error {
	if len(players) == 0 {
		return nil
	}

	unique := deduplicatePlayers(players)
	keys := make([]string, len(unique))
	for i, pl := range unique {
		keys[i] = uintKey(keyPrefixPlayer, pl.PlayerID)
	}

	cached, err := r.store.MGet(ctx, keys)
	missing := unique
	if err == nil {
		missing = make([]football.Player, 0, len(unique))
		for i, pl := range unique {
			if _, hit := cached[keys[i]]; !hit {
				missing = append(missing, pl)
			}
		}
	}

	if len(missing) == 0 {
		return nil
	}

	if err := r.next.SavePlayers(ctx, missing); err != nil {
		return err
	}

	entries := make(map[string][]byte, len(missing))
	for _, pl := range missing {
		if raw, err := json.Marshal(pl); err == nil {
			entries[uintKey(keyPrefixPlayer, pl.PlayerID)] = raw
		}
	}

	_ = r.store.SetMany(ctx, entries, r.ttl)

	return nil
}

// MissingPlayerIDs asks Redis which of the ids are known players and only
// sends the rest to the underlying repository, so the common case (every
// player already stored this run) costs one MGet. A Redis error sends all of
// them. Only players saved through this decorator are cached, so an id found in
// PostgreSQL is not warmed here: there is no player to store under its key.
func (r CachedPlayerRepository) MissingPlayerIDs(ctx context.Context, ids []uint) ([]uint, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	keys := make([]string, len(ids))
	for i, id := range ids {
		keys[i] = uintKey(keyPrefixPlayer, id)
	}

	cached, err := r.store.MGet(ctx, keys)
	if err != nil {
		return r.next.MissingPlayerIDs(ctx, ids)
	}

	unknown := make([]uint, 0, len(ids))

	for i, id := range ids {
		if _, hit := cached[keys[i]]; !hit {
			unknown = append(unknown, id)
		}
	}

	if len(unknown) == 0 {
		return nil, nil
	}

	return r.next.MissingPlayerIDs(ctx, unknown)
}

// ListStagesBySeasonID checks Redis before querying the underlying repository.
func (r CachedSeasonStagesRepository) ListStagesBySeasonID(ctx context.Context, seasonID uint) ([]football.Stage, error) {
	key := uintKey(keyPrefixSeasonStages, seasonID)
	if cached, ok := getJSON[[]football.Stage](ctx, r.store, key); ok {
		return cached, nil
	}

	stages, err := r.next.ListStagesBySeasonID(ctx, seasonID)
	if err != nil {
		return nil, err
	}

	if len(stages) > 0 {
		setJSON(ctx, r.store, key, stages, r.ttl)
	}

	return stages, nil
}

// SaveStages persists the stages and warms the per-season stage list cache so
// downstream handlers (e.g. FetchStandings) avoid both FIFA and Postgres calls.
func (r CachedSeasonStagesRepository) SaveStages(ctx context.Context, stages []football.Stage) error {
	if err := r.next.SaveStages(ctx, stages); err != nil {
		return err
	}

	bySeason := make(map[uint][]football.Stage)
	for _, stage := range stages {
		bySeason[stage.SeasonID] = append(bySeason[stage.SeasonID], stage)
	}

	for seasonID, list := range bySeason {
		setJSON(ctx, r.store, uintKey(keyPrefixSeasonStages, seasonID), list, r.ttl)
	}

	return nil
}

// HasMatchDetails checks Redis before querying PostgreSQL; only positive hits
// are cached so newly played matches are still fetched.
func (r CachedMatchDetailsRepository) HasMatchDetails(ctx context.Context, matchID uint) (bool, error) {
	key := uintKey(keyPrefixMatchDetails, matchID)
	if raw, ok, err := r.store.Get(ctx, key); err == nil && ok && string(raw) == presentMarker {
		return true, nil
	}

	exists, err := r.next.HasMatchDetails(ctx, matchID)
	if err != nil {
		return false, err
	}

	if exists {
		_ = r.store.Set(ctx, key, []byte(presentMarker), r.ttl)
	}

	return exists, nil
}

// SaveMatchDetails persists the match details and marks the match as fetched in
// Redis.
func (r CachedMatchDetailsRepository) SaveMatchDetails(ctx context.Context, details football.MatchDetails) error {
	if err := r.next.SaveMatchDetails(ctx, details); err != nil {
		return err
	}

	_ = r.store.Set(ctx, uintKey(keyPrefixMatchDetails, details.MatchID), []byte(presentMarker), r.ttl)

	return nil
}

func deduplicatePlayers(players []football.Player) []football.Player {
	seen := make(map[uint]struct{}, len(players))
	unique := make([]football.Player, 0, len(players))

	for _, pl := range players {
		if _, dup := seen[pl.PlayerID]; dup {
			continue
		}

		seen[pl.PlayerID] = struct{}{}
		unique = append(unique, pl)
	}

	return unique
}
