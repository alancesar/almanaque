package usecase

import (
	"context"
	"time"

	"almanaque/pkg/football"
)

type (
	// StatisticClient fetches advanced statistics from the fdh-api. Every method
	// answers "no data" with an empty result and a nil error.
	StatisticClient interface {
		GetMatchTeamStatistics(ctx context.Context, ifesID uint) ([]football.TeamStatistics, error)
		GetMatchPlayerStatistics(ctx context.Context, ifesID uint) ([]football.PlayerStatistics, error)
		GetMatchPowerRanking(ctx context.Context, ifesID uint) (football.PowerRanking, error)
		GetSeasonTeamStatistics(ctx context.Context, seasonID uint) ([]football.TeamStatistics, error)
		GetSeasonPlayerStatistics(ctx context.Context, seasonID uint) ([]football.PlayerStatistics, error)
		GetSeasonPowerRanking(ctx context.Context, seasonID uint) (football.PowerRanking, error)
	}

	// StatisticRepository saves advanced statistics and finds the matches still
	// missing each resource: the three of a match are fetched and stored apart.
	StatisticRepository interface {
		ListMatchesMissingTeamStatistics(ctx context.Context, seasonID uint) ([]football.Match, error)
		ListMatchesMissingPlayerStatistics(ctx context.Context, seasonID uint) ([]football.Match, error)
		ListMatchesMissingPowerRanking(ctx context.Context, seasonID uint) ([]football.Match, error)
		SaveMatchTeamStatistics(ctx context.Context, matchID uint, teams []football.TeamStatistics) error
		SaveMatchPlayerStatistics(ctx context.Context, matchID uint, players []football.PlayerStatistics) error
		SaveMatchPowerRanking(ctx context.Context, matchID uint, ranking football.PowerRanking) error
		SaveSeasonStatistics(ctx context.Context, statistics football.SeasonStatistics) error
	}

	// MatchStatisticsReader reads a stored match's advanced statistics.
	MatchStatisticsReader interface {
		GetMatchStatistics(ctx context.Context, matchID uint) (football.MatchStatistics, error)
	}

	// GetMatchStatistics reads a match's stored advanced statistics and power
	// ranking.
	GetMatchStatistics struct {
		r MatchStatisticsReader
	}

	// FetchSeasonStatistics saves a season's advanced statistics and power
	// ranking: every team and player in one call each.
	FetchSeasonStatistics struct {
		c     StatisticClient
		r     StatisticRepository
		pacer pacer
	}

	// FetchMatchTeamStatistics saves the team statistics of each played match of
	// a season that has none stored yet.
	FetchMatchTeamStatistics struct {
		c     StatisticClient
		r     StatisticRepository
		pacer pacer
	}

	// FetchMatchPlayerStatistics saves the player statistics of each played
	// match of a season that has none stored yet.
	FetchMatchPlayerStatistics struct {
		c     StatisticClient
		r     StatisticRepository
		pacer pacer
	}

	// FetchMatchPowerRanking saves the power ranking of each played match of a
	// season that has none stored yet.
	FetchMatchPowerRanking struct {
		c     StatisticClient
		r     StatisticRepository
		pacer pacer
	}

	// pacer spaces requests to the fdh-api, which has no documented rate limit.
	pacer struct {
		delay   time.Duration
		started bool
	}
)

// NewGetMatchStatistics wires a GetMatchStatistics from its repository.
func NewGetMatchStatistics(r MatchStatisticsReader) *GetMatchStatistics {
	return &GetMatchStatistics{
		r: r,
	}
}

// NewFetchSeasonStatistics wires a FetchSeasonStatistics from its client and
// repository. Requests are not spaced until WithDelay says so.
func NewFetchSeasonStatistics(c StatisticClient, r StatisticRepository) *FetchSeasonStatistics {
	return &FetchSeasonStatistics{
		c: c,
		r: r,
	}
}

// NewFetchMatchTeamStatistics wires a FetchMatchTeamStatistics from its client
// and repository. Requests are not spaced until WithDelay says so.
func NewFetchMatchTeamStatistics(c StatisticClient, r StatisticRepository) *FetchMatchTeamStatistics {
	return &FetchMatchTeamStatistics{
		c: c,
		r: r,
	}
}

// NewFetchMatchPlayerStatistics wires a FetchMatchPlayerStatistics from its
// client and repository. Requests are not spaced until WithDelay says so.
func NewFetchMatchPlayerStatistics(c StatisticClient, r StatisticRepository) *FetchMatchPlayerStatistics {
	return &FetchMatchPlayerStatistics{
		c: c,
		r: r,
	}
}

// NewFetchMatchPowerRanking wires a FetchMatchPowerRanking from its client and
// repository. Requests are not spaced until WithDelay says so.
func NewFetchMatchPowerRanking(c StatisticClient, r StatisticRepository) *FetchMatchPowerRanking {
	return &FetchMatchPowerRanking{
		c: c,
		r: r,
	}
}

// WithDelay waits delay between two requests to the fdh-api.
func (uc *FetchSeasonStatistics) WithDelay(delay time.Duration) *FetchSeasonStatistics {
	uc.pacer.delay = delay

	return uc
}

// WithDelay waits delay between two requests to the fdh-api.
func (uc *FetchMatchTeamStatistics) WithDelay(delay time.Duration) *FetchMatchTeamStatistics {
	uc.pacer.delay = delay

	return uc
}

// WithDelay waits delay between two requests to the fdh-api.
func (uc *FetchMatchPlayerStatistics) WithDelay(delay time.Duration) *FetchMatchPlayerStatistics {
	uc.pacer.delay = delay

	return uc
}

// WithDelay waits delay between two requests to the fdh-api.
func (uc *FetchMatchPowerRanking) WithDelay(delay time.Duration) *FetchMatchPowerRanking {
	uc.pacer.delay = delay

	return uc
}

// Execute returns the stored statistics and power ranking of a match; a match
// FIFA has none for comes back with empty lists.
func (uc GetMatchStatistics) Execute(ctx context.Context, matchID uint) (football.MatchStatistics, error) {
	return uc.r.GetMatchStatistics(ctx, matchID)
}

// Execute fetches and saves the season's statistics. A season FIFA has no data
// for (404) saves nothing.
func (uc FetchSeasonStatistics) Execute(ctx context.Context, season football.Season) error {
	pace := uc.pacer

	statistics := football.SeasonStatistics{SeasonID: season.SeasonID}

	if err := pace.wait(ctx); err != nil {
		return err
	}

	teams, err := uc.c.GetSeasonTeamStatistics(ctx, season.SeasonID)
	if err != nil {
		return err
	}

	if err := pace.wait(ctx); err != nil {
		return err
	}

	players, err := uc.c.GetSeasonPlayerStatistics(ctx, season.SeasonID)
	if err != nil {
		return err
	}

	if err := pace.wait(ctx); err != nil {
		return err
	}

	ranking, err := uc.c.GetSeasonPowerRanking(ctx, season.SeasonID)
	if err != nil {
		return err
	}

	statistics.Teams, statistics.Players, statistics.PowerRanking = teams, players, ranking
	if len(teams) == 0 && len(players) == 0 && len(ranking.Entries) == 0 {
		return nil
	}

	return uc.r.SaveSeasonStatistics(ctx, statistics)
}

// Execute fetches and saves the team statistics of the season's played matches
// that have none stored. Matches without an IdIFES are not asked for, and one
// FIFA has no data for is skipped and tried again on the next run.
func (uc FetchMatchTeamStatistics) Execute(ctx context.Context, season football.Season) error {
	matches, err := uc.r.ListMatchesMissingTeamStatistics(ctx, season.SeasonID)
	if err != nil {
		return err
	}

	return fetchEachMatch(ctx, uc.pacer, matches, uc.c.GetMatchTeamStatistics,
		func(teams []football.TeamStatistics) bool { return len(teams) == 0 },
		uc.r.SaveMatchTeamStatistics)
}

// Execute is FetchMatchTeamStatistics.Execute for the player statistics.
func (uc FetchMatchPlayerStatistics) Execute(ctx context.Context, season football.Season) error {
	matches, err := uc.r.ListMatchesMissingPlayerStatistics(ctx, season.SeasonID)
	if err != nil {
		return err
	}

	return fetchEachMatch(ctx, uc.pacer, matches, uc.c.GetMatchPlayerStatistics,
		func(players []football.PlayerStatistics) bool { return len(players) == 0 },
		uc.r.SaveMatchPlayerStatistics)
}

// Execute is FetchMatchTeamStatistics.Execute for the power ranking, which FIFA
// publishes for only some matches.
func (uc FetchMatchPowerRanking) Execute(ctx context.Context, season football.Season) error {
	matches, err := uc.r.ListMatchesMissingPowerRanking(ctx, season.SeasonID)
	if err != nil {
		return err
	}

	return fetchEachMatch(ctx, uc.pacer, matches, uc.c.GetMatchPowerRanking,
		func(ranking football.PowerRanking) bool { return len(ranking.Entries) == 0 },
		uc.r.SaveMatchPowerRanking)
}

// wait blocks for the delay before every request but the first, or until ctx
// is done.
func (p *pacer) wait(ctx context.Context) error {
	if !p.started {
		p.started = true

		return nil
	}

	if p.delay <= 0 {
		return ctx.Err()
	}

	timer := time.NewTimer(p.delay)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// fetchEachMatch asks the fdh-api for one resource of each match by its IdIFES,
// one request at a time spaced by pace, and saves what comes back. An empty
// answer is skipped: FIFA has no data for that match, which a 404 also means.
// An error fails the step and the retry starts again from the matches still
// missing the resource.
func fetchEachMatch[T any](
	ctx context.Context,
	pace pacer,
	matches []football.Match,
	fetch func(ctx context.Context, ifesID uint) (T, error),
	empty func(T) bool,
	save func(ctx context.Context, matchID uint, value T) error,
) error {
	for _, match := range matches {
		if err := pace.wait(ctx); err != nil {
			return err
		}

		value, err := fetch(ctx, match.IFESID)
		if err != nil {
			return err
		}

		if empty(value) {
			continue
		}

		if err := save(ctx, match.MatchID, value); err != nil {
			return err
		}
	}

	return nil
}
