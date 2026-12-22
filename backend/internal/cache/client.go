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
	keyPrefixFIFAInternational  = "api:fifa:international:"
)

type (
	// StatsClient fetches a competition's per-season statistics from FIFA.
	StatsClient interface {
		GetStatsByCompetitionID(ctx context.Context, competitionID uint) (football.CompetitionStats, error)
	}

	// CountriesClient fetches countries from FIFA.
	CountriesClient interface {
		GetCountries(ctx context.Context) ([]football.Country, error)
	}

	// ConfederationsClient fetches confederations from FIFA.
	ConfederationsClient interface {
		GetConfederations(ctx context.Context) ([]football.Confederation, error)
	}

	// TeamClient fetches a team from FIFA.
	TeamClient interface {
		GetTeam(ctx context.Context, teamID uint) (football.Team, error)
	}

	// CityClient fetches a city from FIFA.
	CityClient interface {
		GetCity(ctx context.Context, cityID uint) (football.City, error)
	}

	// PlayerClient fetches a player from FIFA.
	PlayerClient interface {
		GetPlayer(ctx context.Context, playerID uint) (football.Player, error)
	}

	// MatchTimelineClient fetches a match's timeline from FIFA.
	MatchTimelineClient interface {
		GetMatchTimeline(ctx context.Context, matchID uint) (football.MatchTimeline, error)
	}

	// InternationalMatchesClient fetches the matches between two teams from FIFA.
	InternationalMatchesClient interface {
		GetInternationalMatches(ctx context.Context, teamAID, teamBID uint) ([]football.InternationalMatch, error)
	}

	// CachedStatsClient decorates a StatsClient with a short-lived Redis cache
	// keyed by competition ID.
	CachedStatsClient struct {
		next  StatsClient
		store Store
		ttl   time.Duration
	}

	// CachedCountriesClient decorates a CountriesClient with a short-lived
	// Redis cache.
	CachedCountriesClient struct {
		next  CountriesClient
		store Store
		ttl   time.Duration
	}

	// CachedConfederationsClient decorates a ConfederationsClient with a
	// short-lived Redis cache.
	CachedConfederationsClient struct {
		next  ConfederationsClient
		store Store
		ttl   time.Duration
	}

	// CachedTeamClient decorates a TeamClient with a short-lived Redis cache
	// keyed by team ID.
	CachedTeamClient struct {
		next  TeamClient
		store Store
		ttl   time.Duration
	}

	// CachedCityClient decorates a CityClient with a short-lived Redis cache
	// keyed by city ID.
	CachedCityClient struct {
		next  CityClient
		store Store
		ttl   time.Duration
	}

	// CachedPlayerClient decorates a PlayerClient with a short-lived Redis
	// cache keyed by player ID.
	CachedPlayerClient struct {
		next  PlayerClient
		store Store
		ttl   time.Duration
	}

	// CachedMatchTimelineClient decorates a MatchTimelineClient with a
	// short-lived Redis cache keyed by match ID.
	CachedMatchTimelineClient struct {
		next  MatchTimelineClient
		store Store
		ttl   time.Duration
	}

	// CachedInternationalMatchesClient decorates an InternationalMatchesClient
	// with a Redis cache keyed by the pair of teams, in either order. It is the
	// one decorator cmd/api uses.
	CachedInternationalMatchesClient struct {
		next  InternationalMatchesClient
		store Store
		ttl   time.Duration
	}
)

// NewCachedStatsClient wraps next with a Redis cache using ttl for every entry.
func NewCachedStatsClient(next StatsClient, store Store, ttl time.Duration) *CachedStatsClient {
	return &CachedStatsClient{
		next:  next,
		store: store,
		ttl:   ttl,
	}
}

// NewCachedCountriesClient wraps next with a Redis cache using ttl for every entry.
func NewCachedCountriesClient(next CountriesClient, store Store, ttl time.Duration) *CachedCountriesClient {
	return &CachedCountriesClient{
		next:  next,
		store: store,
		ttl:   ttl,
	}
}

// NewCachedConfederationsClient wraps next with a Redis cache using ttl for every entry.
func NewCachedConfederationsClient(next ConfederationsClient, store Store, ttl time.Duration) *CachedConfederationsClient {
	return &CachedConfederationsClient{
		next:  next,
		store: store,
		ttl:   ttl,
	}
}

// NewCachedTeamClient wraps next with a Redis cache using ttl for every entry.
func NewCachedTeamClient(next TeamClient, store Store, ttl time.Duration) *CachedTeamClient {
	return &CachedTeamClient{
		next:  next,
		store: store,
		ttl:   ttl,
	}
}

// NewCachedCityClient wraps next with a Redis cache using ttl for every entry.
func NewCachedCityClient(next CityClient, store Store, ttl time.Duration) *CachedCityClient {
	return &CachedCityClient{
		next:  next,
		store: store,
		ttl:   ttl,
	}
}

// NewCachedPlayerClient wraps next with a Redis cache using ttl for every entry.
func NewCachedPlayerClient(next PlayerClient, store Store, ttl time.Duration) *CachedPlayerClient {
	return &CachedPlayerClient{
		next:  next,
		store: store,
		ttl:   ttl,
	}
}

// NewCachedMatchTimelineClient wraps next with a Redis cache using ttl for every entry.
func NewCachedMatchTimelineClient(next MatchTimelineClient, store Store, ttl time.Duration) *CachedMatchTimelineClient {
	return &CachedMatchTimelineClient{
		next:  next,
		store: store,
		ttl:   ttl,
	}
}

// NewCachedInternationalMatchesClient wraps next with a Redis cache using ttl for every entry.
func NewCachedInternationalMatchesClient(next InternationalMatchesClient, store Store, ttl time.Duration) *CachedInternationalMatchesClient {
	return &CachedInternationalMatchesClient{
		next:  next,
		store: store,
		ttl:   ttl,
	}
}

// GetStatsByCompetitionID checks Redis before calling the FIFA API.
func (c CachedStatsClient) GetStatsByCompetitionID(ctx context.Context, competitionID uint) (football.CompetitionStats, error) {
	return cachedFetch(ctx, c.store, uintKey(keyPrefixFIFAStats, competitionID), c.ttl, func(ctx context.Context) (football.CompetitionStats, error) {
		return c.next.GetStatsByCompetitionID(ctx, competitionID)
	})
}

// GetCountries checks Redis before calling the FIFA API.
func (c CachedCountriesClient) GetCountries(ctx context.Context) ([]football.Country, error) {
	return cachedFetch(ctx, c.store, keyPrefixFIFACountries, c.ttl, c.next.GetCountries)
}

// GetConfederations checks Redis before calling the FIFA API.
func (c CachedConfederationsClient) GetConfederations(ctx context.Context) ([]football.Confederation, error) {
	return cachedFetch(ctx, c.store, keyPrefixFIFAConfederations, c.ttl, c.next.GetConfederations)
}

// GetTeam checks Redis before calling the FIFA API.
func (c CachedTeamClient) GetTeam(ctx context.Context, teamID uint) (football.Team, error) {
	return cachedFetch(ctx, c.store, uintKey(keyPrefixFIFATeam, teamID), c.ttl, func(ctx context.Context) (football.Team, error) {
		return c.next.GetTeam(ctx, teamID)
	})
}

// GetCity checks Redis before calling the FIFA API.
func (c CachedCityClient) GetCity(ctx context.Context, cityID uint) (football.City, error) {
	return cachedFetch(ctx, c.store, uintKey(keyPrefixFIFACity, cityID), c.ttl, func(ctx context.Context) (football.City, error) {
		return c.next.GetCity(ctx, cityID)
	})
}

// GetPlayer checks Redis before calling the FIFA API. Only a found player is
// cached: an unknown one stays an error, so a retry asks FIFA again.
func (c CachedPlayerClient) GetPlayer(ctx context.Context, playerID uint) (football.Player, error) {
	return cachedFetch(ctx, c.store, uintKey(keyPrefixFIFAPlayer, playerID), c.ttl, func(ctx context.Context) (football.Player, error) {
		return c.next.GetPlayer(ctx, playerID)
	})
}

// GetMatchTimeline checks Redis before calling the FIFA API.
func (c CachedMatchTimelineClient) GetMatchTimeline(ctx context.Context, matchID uint) (football.MatchTimeline, error) {
	return cachedFetch(ctx, c.store, uintKey(keyPrefixFIFATimeline, matchID), c.ttl, func(ctx context.Context) (football.MatchTimeline, error) {
		return c.next.GetMatchTimeline(ctx, matchID)
	})
}

// GetInternationalMatches checks Redis before calling the FIFA API, which
// answers the same list whichever team comes first.
func (c CachedInternationalMatchesClient) GetInternationalMatches(ctx context.Context, teamAID, teamBID uint) ([]football.InternationalMatch, error) {
	first, second := min(teamAID, teamBID), max(teamAID, teamBID)
	key := uintKey(uintKey(keyPrefixFIFAInternational, first)+":", second)

	return cachedFetch(ctx, c.store, key, c.ttl, func(ctx context.Context) ([]football.InternationalMatch, error) {
		return c.next.GetInternationalMatches(ctx, first, second)
	})
}
