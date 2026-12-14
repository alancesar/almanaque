package cache

import (
	"context"
	"time"

	"almanaque/pkg/football"
)

const (
	keyPrefixFIFAStats          = "ingest:fifa:stats:"
	keyPrefixFIFACountries      = "ingest:fifa:countries"
	keyPrefixFIFAConfederations = "ingest:fifa:confederations"
	keyPrefixFIFATeam           = "ingest:fifa:team:"
	keyPrefixFIFACity           = "ingest:fifa:city:"
	keyPrefixFIFAPlayer         = "ingest:fifa:player:"
	keyPrefixFIFATimeline       = "ingest:fifa:timeline:"
)

type (
	// IngestionClient is the FIFA API surface used by cmd/worker.
	// *fifa.Client satisfies it directly.
	IngestionClient interface {
		GetCountries(ctx context.Context) ([]football.Country, error)
		GetConfederations(ctx context.Context) ([]football.Confederation, error)
		GetCompetition(ctx context.Context, competitionID uint) (football.Competition, error)
		GetSeason(ctx context.Context, seasonID uint) (football.Season, error)
		GetStatsByCompetitionID(ctx context.Context, competitionID uint) (football.CompetitionStats, error)
		GetStagesBySeasonID(ctx context.Context, seasonID uint) ([]football.Stage, error)
		GetGroupsBySeasonID(ctx context.Context, seasonID uint) ([]football.Group, error)
		GetStadiumsBySeasonID(ctx context.Context, seasonID uint) ([]football.Stadium, error)
		GetCity(ctx context.Context, cityID uint) (football.City, error)
		GetSquads(ctx context.Context, competitionID, seasonID uint) ([]football.Squad, error)
		GetTeam(ctx context.Context, teamID uint) (football.Team, error)
		GetPlayer(ctx context.Context, playerID uint) (football.Player, error)
		GetPlayerPhotos(ctx context.Context, seasonID uint) ([]football.PlayerPhoto, error)
		GetCoaches(ctx context.Context, seasonID uint) ([]football.Coach, error)
		GetQualifiedTeams(ctx context.Context, seasonID uint) ([]football.QualifiedTeam, error)
		GetBroadcasts(ctx context.Context, seasonID uint, countryCode string) ([]football.Broadcast, error)
		GetMatchesBySeasonID(ctx context.Context, seasonID uint) ([]football.Match, error)
		GetSeasonChampionID(ctx context.Context, seasonID uint) (*uint, error)
		GetStandings(ctx context.Context, seasonID, stageID uint) ([]football.Standing, error)
		GetThirdPlaceStandings(ctx context.Context, seasonID uint) ([]football.Standing, error)
		GetTopScorers(ctx context.Context, seasonID uint) ([]football.TopScorer, error)
		GetTopAttempts(ctx context.Context, seasonID uint) ([]football.TopAttempt, error)
		GetTopCards(ctx context.Context, seasonID uint) ([]football.TopCard, error)
		GetTopSavers(ctx context.Context, seasonID uint) ([]football.TopSaver, error)
		GetSeasonAwards(ctx context.Context, seasonID uint) ([]football.SeasonAward, error)
		GetMatchDetails(ctx context.Context, matchID uint) (football.MatchDetails, error)
		GetMatchTimeline(ctx context.Context, matchID uint) (football.MatchTimeline, error)
	}

	// CachedClient decorates an IngestionClient with a short-lived Redis cache
	// on FIFA endpoints requested repeatedly with the same arguments during
	// ingestion (such as competition statistics across all seasons).
	CachedClient struct {
		IngestionClient
		store Store
		ttl   time.Duration
	}
)

// NewCachedClient wraps next with a Redis cache using ttl for every entry.
func NewCachedClient(next IngestionClient, store Store, ttl time.Duration) *CachedClient {
	return &CachedClient{
		IngestionClient: next,
		store:           store,
		ttl:             ttl,
	}
}

// GetStatsByCompetitionID checks Redis before calling the FIFA API.
func (c CachedClient) GetStatsByCompetitionID(ctx context.Context, competitionID uint) (football.CompetitionStats, error) {
	key := uintKey(keyPrefixFIFAStats, competitionID)
	if cached, ok := getJSON[football.CompetitionStats](ctx, c.store, key); ok {
		return cached, nil
	}

	stats, err := c.IngestionClient.GetStatsByCompetitionID(ctx, competitionID)
	if err != nil {
		return football.CompetitionStats{}, err
	}

	setJSON(ctx, c.store, key, stats, c.ttl)

	return stats, nil
}

// GetCountries checks Redis before calling the FIFA API.
func (c CachedClient) GetCountries(ctx context.Context) ([]football.Country, error) {
	if cached, ok := getJSON[[]football.Country](ctx, c.store, keyPrefixFIFACountries); ok {
		return cached, nil
	}

	countries, err := c.IngestionClient.GetCountries(ctx)
	if err != nil {
		return nil, err
	}

	setJSON(ctx, c.store, keyPrefixFIFACountries, countries, c.ttl)

	return countries, nil
}

// GetConfederations checks Redis before calling the FIFA API.
func (c CachedClient) GetConfederations(ctx context.Context) ([]football.Confederation, error) {
	if cached, ok := getJSON[[]football.Confederation](ctx, c.store, keyPrefixFIFAConfederations); ok {
		return cached, nil
	}

	confederations, err := c.IngestionClient.GetConfederations(ctx)
	if err != nil {
		return nil, err
	}

	setJSON(ctx, c.store, keyPrefixFIFAConfederations, confederations, c.ttl)

	return confederations, nil
}

// GetTeam checks Redis before calling the FIFA API.
func (c CachedClient) GetTeam(ctx context.Context, teamID uint) (football.Team, error) {
	key := uintKey(keyPrefixFIFATeam, teamID)
	if cached, ok := getJSON[football.Team](ctx, c.store, key); ok {
		return cached, nil
	}

	team, err := c.IngestionClient.GetTeam(ctx, teamID)
	if err != nil {
		return football.Team{}, err
	}

	setJSON(ctx, c.store, key, team, c.ttl)

	return team, nil
}

// GetPlayer checks Redis before calling the FIFA API. Only a found player is
// cached: an unknown one stays an error, so a retry asks FIFA again.
func (c CachedClient) GetPlayer(ctx context.Context, playerID uint) (football.Player, error) {
	key := uintKey(keyPrefixFIFAPlayer, playerID)
	if cached, ok := getJSON[football.Player](ctx, c.store, key); ok {
		return cached, nil
	}

	player, err := c.IngestionClient.GetPlayer(ctx, playerID)
	if err != nil {
		return football.Player{}, err
	}

	setJSON(ctx, c.store, key, player, c.ttl)

	return player, nil
}

// GetCity checks Redis before calling the FIFA API.
func (c CachedClient) GetCity(ctx context.Context, cityID uint) (football.City, error) {
	key := uintKey(keyPrefixFIFACity, cityID)
	if cached, ok := getJSON[football.City](ctx, c.store, key); ok {
		return cached, nil
	}

	city, err := c.IngestionClient.GetCity(ctx, cityID)
	if err != nil {
		return football.City{}, err
	}

	setJSON(ctx, c.store, key, city, c.ttl)

	return city, nil
}

// GetMatchTimeline checks Redis before calling the FIFA API.
func (c CachedClient) GetMatchTimeline(ctx context.Context, matchID uint) (football.MatchTimeline, error) {
	key := uintKey(keyPrefixFIFATimeline, matchID)
	if cached, ok := getJSON[football.MatchTimeline](ctx, c.store, key); ok {
		return cached, nil
	}

	timeline, err := c.IngestionClient.GetMatchTimeline(ctx, matchID)
	if err != nil {
		return football.MatchTimeline{}, err
	}

	setJSON(ctx, c.store, key, timeline, c.ttl)

	return timeline, nil
}
