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
	// IngestionRepository is the persistence surface used by cmd/consumer.
	// *database.Postgres satisfies it directly.
	IngestionRepository interface {
		SaveCountries(ctx context.Context, countries []football.Country) error
		SaveConfederations(ctx context.Context, confederations []football.Confederation) error
		GetCompetitionByID(ctx context.Context, competitionID uint) (football.Competition, error)
		SaveCompetition(ctx context.Context, competition football.Competition) error
		SaveSeason(ctx context.Context, season football.Season) error
		SaveStages(ctx context.Context, stages []football.Stage) error
		ListStagesBySeasonID(ctx context.Context, seasonID uint) ([]football.Stage, error)
		SaveGroups(ctx context.Context, groups []football.Group) error
		GetCityByID(ctx context.Context, cityID uint) (football.City, error)
		SaveCity(ctx context.Context, city football.City) error
		SaveStadiums(ctx context.Context, stadiums []football.Stadium) error
		GetTeamByID(ctx context.Context, teamID uint) (football.Team, error)
		SaveTeam(ctx context.Context, team football.Team) error
		GetPlayerByID(ctx context.Context, playerID uint) (football.Player, error)
		SavePlayer(ctx context.Context, player football.Player) error
		SavePlayers(ctx context.Context, players []football.Player) error
		SavePlayerPhotos(ctx context.Context, photos []football.PlayerPhoto) error
		SaveCoaches(ctx context.Context, coaches []football.Coach) error
		MissingPlayerIDs(ctx context.Context, ids []uint) ([]uint, error)
		SaveSquadPlayers(ctx context.Context, squadPlayers []football.SquadPlayer) error
		SaveMatches(ctx context.Context, matches []football.Match) error
		SaveSeasonHostTeams(ctx context.Context, seasonID uint, teamIDs []uint) error
		SaveSeasonQualifiedTeams(ctx context.Context, seasonID uint, teamIDs []uint) error
		ListBroadcastCountries(ctx context.Context, seasonID uint) ([]football.BroadcastCountry, error)
		SaveSeasonBroadcasts(ctx context.Context, seasonID uint, countryCode string, broadcasts []football.Broadcast) error
		SaveSeasonChampion(ctx context.Context, seasonID, teamID uint) error
		SaveSeasonStats(ctx context.Context, stats football.SeasonStats) error
		SaveStandings(ctx context.Context, standings []football.Standing) error
		SaveThirdPlaceStandings(ctx context.Context, seasonID uint, standings []football.Standing) error
		SaveTopScorers(ctx context.Context, scorers []football.TopScorer) error
		SaveTopAttempts(ctx context.Context, attempts []football.TopAttempt) error
		SaveTopCards(ctx context.Context, cards []football.TopCard) error
		SaveTopSavers(ctx context.Context, savers []football.TopSaver) error
		SaveSeasonAwards(ctx context.Context, awards []football.SeasonAward) error
		HasMatchDetails(ctx context.Context, matchID uint) (bool, error)
		SaveMatchDetails(ctx context.Context, details football.MatchDetails) error
		SaveMatchTimeline(ctx context.Context, timeline football.MatchTimeline) error
		SaveFailedEvent(ctx context.Context, eventID, eventType, payload, reason string) error
	}

	// CachedRepository decorates an IngestionRepository with a short-lived Redis
	// cache on lookups and writes that repeat across seasons, matches or
	// re-runs during ingestion.
	CachedRepository struct {
		IngestionRepository
		store Store
		ttl   time.Duration
	}
)

// NewCachedRepository wraps next with a Redis cache using ttl for every entry.
func NewCachedRepository(next IngestionRepository, store Store, ttl time.Duration) *CachedRepository {
	return &CachedRepository{
		IngestionRepository: next,
		store:               store,
		ttl:                 ttl,
	}
}

// GetCompetitionByID checks Redis before querying the underlying repository.
func (r CachedRepository) GetCompetitionByID(ctx context.Context, competitionID uint) (football.Competition, error) {
	key := uintKey(keyPrefixCompetition, competitionID)
	if cached, ok := getJSON[football.Competition](ctx, r.store, key); ok {
		return cached, nil
	}

	comp, err := r.IngestionRepository.GetCompetitionByID(ctx, competitionID)
	if err != nil {
		return football.Competition{}, err
	}

	setJSON(ctx, r.store, key, comp, r.ttl)

	return comp, nil
}

// SaveCompetition persists the competition and warms its cache entry.
func (r CachedRepository) SaveCompetition(ctx context.Context, competition football.Competition) error {
	if err := r.IngestionRepository.SaveCompetition(ctx, competition); err != nil {
		return err
	}

	setJSON(ctx, r.store, uintKey(keyPrefixCompetition, competition.CompetitionID), competition, r.ttl)

	return nil
}

// GetCityByID checks Redis before querying the underlying repository.
func (r CachedRepository) GetCityByID(ctx context.Context, cityID uint) (football.City, error) {
	key := uintKey(keyPrefixCity, cityID)
	if cached, ok := getJSON[football.City](ctx, r.store, key); ok {
		return cached, nil
	}

	city, err := r.IngestionRepository.GetCityByID(ctx, cityID)
	if err != nil {
		return football.City{}, err
	}

	setJSON(ctx, r.store, key, city, r.ttl)

	return city, nil
}

// SaveCity persists the city and warms its cache entry.
func (r CachedRepository) SaveCity(ctx context.Context, city football.City) error {
	if err := r.IngestionRepository.SaveCity(ctx, city); err != nil {
		return err
	}

	setJSON(ctx, r.store, uintKey(keyPrefixCity, city.CityID), city, r.ttl)

	return nil
}

// GetTeamByID checks Redis before querying the underlying repository.
func (r CachedRepository) GetTeamByID(ctx context.Context, teamID uint) (football.Team, error) {
	key := uintKey(keyPrefixTeam, teamID)
	if cached, ok := getJSON[football.Team](ctx, r.store, key); ok {
		return cached, nil
	}

	team, err := r.IngestionRepository.GetTeamByID(ctx, teamID)
	if err != nil {
		return football.Team{}, err
	}

	setJSON(ctx, r.store, key, team, r.ttl)

	return team, nil
}

// SaveTeam persists the team and warms its cache entry.
func (r CachedRepository) SaveTeam(ctx context.Context, team football.Team) error {
	if err := r.IngestionRepository.SaveTeam(ctx, team); err != nil {
		return err
	}

	setJSON(ctx, r.store, uintKey(keyPrefixTeam, team.TeamID), team, r.ttl)

	return nil
}

// GetPlayerByID checks Redis before querying the underlying repository.
func (r CachedRepository) GetPlayerByID(ctx context.Context, playerID uint) (football.Player, error) {
	key := uintKey(keyPrefixPlayer, playerID)
	if cached, ok := getJSON[football.Player](ctx, r.store, key); ok {
		return cached, nil
	}

	player, err := r.IngestionRepository.GetPlayerByID(ctx, playerID)
	if err != nil {
		return football.Player{}, err
	}

	setJSON(ctx, r.store, key, player, r.ttl)

	return player, nil
}

// SavePlayer persists the player and warms its cache entry.
func (r CachedRepository) SavePlayer(ctx context.Context, player football.Player) error {
	if err := r.IngestionRepository.SavePlayer(ctx, player); err != nil {
		return err
	}

	setJSON(ctx, r.store, uintKey(keyPrefixPlayer, player.PlayerID), player, r.ttl)

	return nil
}

// SavePlayers filters out players already cached in Redis via a single MGet,
// persists only the uncached subset in bulk, and caches them with a pipeline.
func (r CachedRepository) SavePlayers(ctx context.Context, players []football.Player) error {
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

	if err := r.IngestionRepository.SavePlayers(ctx, missing); err != nil {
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
func (r CachedRepository) MissingPlayerIDs(ctx context.Context, ids []uint) ([]uint, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	keys := make([]string, len(ids))
	for i, id := range ids {
		keys[i] = uintKey(keyPrefixPlayer, id)
	}

	cached, err := r.store.MGet(ctx, keys)
	if err != nil {
		return r.IngestionRepository.MissingPlayerIDs(ctx, ids)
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

	return r.IngestionRepository.MissingPlayerIDs(ctx, unknown)
}

// ListStagesBySeasonID checks Redis before querying the underlying repository.
func (r CachedRepository) ListStagesBySeasonID(ctx context.Context, seasonID uint) ([]football.Stage, error) {
	key := uintKey(keyPrefixSeasonStages, seasonID)
	if cached, ok := getJSON[[]football.Stage](ctx, r.store, key); ok {
		return cached, nil
	}

	stages, err := r.IngestionRepository.ListStagesBySeasonID(ctx, seasonID)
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
func (r CachedRepository) SaveStages(ctx context.Context, stages []football.Stage) error {
	if err := r.IngestionRepository.SaveStages(ctx, stages); err != nil {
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
func (r CachedRepository) HasMatchDetails(ctx context.Context, matchID uint) (bool, error) {
	key := uintKey(keyPrefixMatchDetails, matchID)
	if raw, ok, err := r.store.Get(ctx, key); err == nil && ok && string(raw) == presentMarker {
		return true, nil
	}

	exists, err := r.IngestionRepository.HasMatchDetails(ctx, matchID)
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
func (r CachedRepository) SaveMatchDetails(ctx context.Context, details football.MatchDetails) error {
	if err := r.IngestionRepository.SaveMatchDetails(ctx, details); err != nil {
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
