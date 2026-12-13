package usecase

import (
	"context"
	"time"

	"fifa-dataset/pkg/football"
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
	// missing theirs.
	StatisticRepository interface {
		ListMatchesMissingStatistics(ctx context.Context, seasonID uint) ([]football.Match, error)
		SaveMatchStatistics(ctx context.Context, statistics football.MatchStatistics) error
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

	// FetchMatchStatistics saves the advanced statistics and power ranking of
	// each played match of a season that has none stored yet.
	FetchMatchStatistics struct {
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

// NewFetchMatchStatistics wires a FetchMatchStatistics from its client and
// repository. Requests are not spaced until WithDelay says so.
func NewFetchMatchStatistics(c StatisticClient, r StatisticRepository) *FetchMatchStatistics {
	return &FetchMatchStatistics{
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
func (uc *FetchMatchStatistics) WithDelay(delay time.Duration) *FetchMatchStatistics {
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

// Execute fetches and saves the statistics of the season's played matches that
// have none stored. Matches without an IdIFES are not asked for, and one FIFA
// has no data for is skipped and tried again on the next run.
func (uc FetchMatchStatistics) Execute(ctx context.Context, season football.Season) error {
	matches, err := uc.r.ListMatchesMissingStatistics(ctx, season.SeasonID)
	if err != nil {
		return err
	}

	pace := uc.pacer

	for _, match := range matches {
		statistics, err := uc.fetch(ctx, &pace, match)
		if err != nil {
			return err
		}

		if len(statistics.Teams) == 0 && len(statistics.Players) == 0 && len(statistics.PowerRanking.Entries) == 0 {
			continue
		}

		if err := uc.r.SaveMatchStatistics(ctx, statistics); err != nil {
			return err
		}
	}

	return nil
}

func (uc FetchMatchStatistics) fetch(ctx context.Context, pace *pacer, match football.Match) (football.MatchStatistics, error) {
	statistics := football.MatchStatistics{MatchID: match.MatchID}

	if err := pace.wait(ctx); err != nil {
		return statistics, err
	}

	teams, err := uc.c.GetMatchTeamStatistics(ctx, match.IFESID)
	if err != nil {
		return statistics, err
	}

	if err := pace.wait(ctx); err != nil {
		return statistics, err
	}

	players, err := uc.c.GetMatchPlayerStatistics(ctx, match.IFESID)
	if err != nil {
		return statistics, err
	}

	if err := pace.wait(ctx); err != nil {
		return statistics, err
	}

	ranking, err := uc.c.GetMatchPowerRanking(ctx, match.IFESID)
	if err != nil {
		return statistics, err
	}

	statistics.Teams, statistics.Players, statistics.PowerRanking = teams, players, ranking

	return statistics, nil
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
