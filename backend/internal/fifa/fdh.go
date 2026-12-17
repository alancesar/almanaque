package fifa

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"

	"almanaque/pkg/football"
)

const (
	// possessionName is the one metric FIFA sends as a fraction (0.60) where
	// api.fifa.com sends a percentage; it is scaled to a percentage on mapping.
	possessionName = "Possession"
	// noOwnerKey is the team key FIFA uses for the entry that belongs to no team
	// (it carries a single Possession metric).
	noOwnerKey = "-1"

	percent = 100
)

type (
	// FDHClient is a read-only client for FIFA's undocumented advanced
	// statistics API (https://fdh-api.fifa.com/v1, see docs/fdh-api.md).
	// Its match routes are keyed by the match's IdIFES, not by IdMatch.
	//
	// Every method treats a 404 as "no data" and returns the zero value with a
	// nil error: coverage differs by edition and by match (the power ranking
	// exists for one season only), and a missing resource must never fail an
	// ingestion run. Any other status is an error, so a 5xx is retried.
	FDHClient struct {
		client Client
	}

	// StatisticResponse is one [name, value, isPostMatch] triple of the
	// fdh-api's statistics. isPostMatch is not read: it was true in every
	// sample and its meaning is unconfirmed.
	StatisticResponse struct {
		Name  string
		Value float64
	}

	// StatisticsResponse is a statistics payload: an object indexed by team ID
	// or player ID, each value a list of triples.
	StatisticsResponse map[string][]StatisticResponse

	// PowerRankingResponse is FIFA's performance ranking of a match or a
	// season. Its names (12 languages), pictures and the season's
	// tournamentHistory are not read.
	PowerRankingResponse struct {
		OutfieldPlayers []PowerRankingPlayerResponse `json:"outfieldPlayers"`
		Goalkeepers     []PowerRankingPlayerResponse `json:"goalkeepers"`
	}

	// PowerRankingPlayerResponse is one player of a power ranking. Outfield
	// players carry the attacking, defensive and creativity fields and
	// goalkeepers the in-possession and defending-the-goal ones, so every
	// field is optional.
	PowerRankingPlayerResponse struct {
		TeamID   uint `json:"teamId"`
		PlayerID uint `json:"playerId"`

		AttackingScore          *float64 `json:"attackingScore"`
		AttackingRank           *uint    `json:"attackingRank"`
		AttackingRankChange     *int     `json:"attackingRankChange"`
		AttackingRankWithinTeam *uint    `json:"attackingRankWithinTeam"`

		DefensiveScore          *float64 `json:"defensiveScore"`
		DefensiveRank           *uint    `json:"defensiveRank"`
		DefensiveRankChange     *int     `json:"defensiveRankChange"`
		DefensiveRankWithinTeam *uint    `json:"defensiveRankWithinTeam"`

		CreativityScore          *float64 `json:"creativityScore"`
		CreativityRank           *uint    `json:"creativityRank"`
		CreativityRankChange     *int     `json:"creativityRankChange"`
		CreativityRankWithinTeam *uint    `json:"creativityRankWithinTeam"`

		InPossessionScore      *float64 `json:"inPossessionScore"`
		InPossessionRank       *uint    `json:"inPossessionRank"`
		InPossessionRankChange *int     `json:"inPossessionRankChange"`

		DefendingTheGoalScore      *float64 `json:"defendingTheGoalScore"`
		DefendingTheGoalRank       *uint    `json:"defendingTheGoalRank"`
		DefendingTheGoalRankChange *int     `json:"defendingTheGoalRankChange"`
	}
)

// NewFDHClient returns an FDHClient rooted at basePath, an API root with no
// trailing slash (e.g. "https://fdh-api.fifa.com/v1"). When transport is nil,
// it falls back to http.DefaultTransport.
func NewFDHClient(basePath string, transport http.RoundTripper) *FDHClient {
	return &FDHClient{client: *NewClient(basePath, transport)}
}

// GetMatchTeamStatistics returns the metrics of each team of a match.
//
// GET /stats/match/{idIFES}/teams.json. The key is the match's IdIFES. An
// entry FIFA files under -1 comes back as TeamID 0.
func (c FDHClient) GetMatchTeamStatistics(ctx context.Context, ifesID uint) ([]football.TeamStatistics, error) {
	return c.getTeamStatistics(ctx, fmt.Sprintf("%s/stats/match/%d/teams.json", c.client.BasePath, ifesID))
}

// GetMatchPlayerStatistics returns the metrics of each player of a match.
//
// GET /stats/match/{idIFES}/players.json.
func (c FDHClient) GetMatchPlayerStatistics(ctx context.Context, ifesID uint) ([]football.PlayerStatistics, error) {
	return c.getPlayerStatistics(ctx, fmt.Sprintf("%s/stats/match/%d/players.json", c.client.BasePath, ifesID))
}

// GetSeasonTeamStatistics returns the metrics of every team of a season in one
// call.
//
// GET /stats/season/{idSeason}/teams.json. Not in FIFA's site bundle; found in
// a third-party repository and confirmed live.
func (c FDHClient) GetSeasonTeamStatistics(ctx context.Context, seasonID uint) ([]football.TeamStatistics, error) {
	return c.getTeamStatistics(ctx, fmt.Sprintf("%s/stats/season/%d/teams.json", c.client.BasePath, seasonID))
}

// GetSeasonPlayerStatistics returns the metrics of every player of a season in
// one call (about 5 MB for the 2026 World Cup).
//
// GET /stats/season/{idSeason}/players.json.
func (c FDHClient) GetSeasonPlayerStatistics(ctx context.Context, seasonID uint) ([]football.PlayerStatistics, error) {
	return c.getPlayerStatistics(ctx, fmt.Sprintf("%s/stats/season/%d/players.json", c.client.BasePath, seasonID))
}

// GetMatchPowerRanking returns the performance ranking of a match.
//
// GET /powerranking/match/{idIFES}.json. Matches without one answer 404 (the
// 2022 final), which is an empty ranking.
func (c FDHClient) GetMatchPowerRanking(ctx context.Context, ifesID uint) (football.PowerRanking, error) {
	return c.getPowerRanking(ctx, fmt.Sprintf("%s/powerranking/match/%d.json", c.client.BasePath, ifesID))
}

// GetSeasonPowerRanking returns the performance ranking of a season.
//
// GET /powerranking/season/{idSeason}.json. It only exists for 285023 (the 2026
// World Cup); every other season answers 404, which is an empty ranking.
func (c FDHClient) GetSeasonPowerRanking(ctx context.Context, seasonID uint) (football.PowerRanking, error) {
	return c.getPowerRanking(ctx, fmt.Sprintf("%s/powerranking/season/%d.json", c.client.BasePath, seasonID))
}

// UnmarshalJSON decodes a [name, value, isPostMatch] triple.
func (s *StatisticResponse) UnmarshalJSON(data []byte) error {
	var triple []json.RawMessage
	if err := json.Unmarshal(data, &triple); err != nil {
		return err
	}

	const minLength = 2
	if len(triple) < minLength {
		return fmt.Errorf("statistic triple has %d elements, want at least %d", len(triple), minLength)
	}

	if err := json.Unmarshal(triple[0], &s.Name); err != nil {
		return err
	}

	// A null or non-numeric value is kept as 0 rather than failing the whole
	// payload: the name is data even when its value is not usable.
	_ = json.Unmarshal(triple[1], &s.Value)

	return nil
}

// ToDomain maps the ranking to its domain entity: one entry per player and
// category, outfield players first.
func (pr PowerRankingResponse) ToDomain() football.PowerRanking {
	entries := make([]football.PowerRankingEntry, 0, 3*len(pr.OutfieldPlayers)+2*len(pr.Goalkeepers))

	for _, player := range pr.OutfieldPlayers {
		entries = append(entries, player.outfieldEntries()...)
	}

	for _, player := range pr.Goalkeepers {
		entries = append(entries, player.goalkeeperEntries()...)
	}

	return football.PowerRanking{Entries: entries}
}

func (c FDHClient) getTeamStatistics(ctx context.Context, url string) ([]football.TeamStatistics, error) {
	response, err := c.getStatistics(ctx, url)
	if err != nil {
		return nil, err
	}

	return response.teams(), nil
}

func (c FDHClient) getPlayerStatistics(ctx context.Context, url string) ([]football.PlayerStatistics, error) {
	response, err := c.getStatistics(ctx, url)
	if err != nil {
		return nil, err
	}

	return response.players(), nil
}

func (c FDHClient) getStatistics(ctx context.Context, url string) (StatisticsResponse, error) {
	var response StatisticsResponse
	if err := c.doGetOptional(ctx, url, &response); err != nil {
		return nil, err
	}

	return response, nil
}

func (c FDHClient) getPowerRanking(ctx context.Context, url string) (football.PowerRanking, error) {
	var response PowerRankingResponse
	if err := c.doGetOptional(ctx, url, &response); err != nil {
		return football.PowerRanking{}, err
	}

	return response.ToDomain(), nil
}

// doGetOptional is doGet that leaves output untouched on a 404.
func (c FDHClient) doGetOptional(ctx context.Context, url string, output any) error {
	err := c.client.doGet(ctx, url, output)

	var statusErr *StatusError
	if errors.As(err, &statusErr) && statusErr.StatusCode == http.StatusNotFound {
		return nil
	}

	return err
}

func (pr PowerRankingPlayerResponse) outfieldEntries() []football.PowerRankingEntry {
	return pr.entries(
		pr.entry(football.PowerRankingAttacking, pr.AttackingScore, pr.AttackingRank, pr.AttackingRankChange, pr.AttackingRankWithinTeam),
		pr.entry(football.PowerRankingDefensive, pr.DefensiveScore, pr.DefensiveRank, pr.DefensiveRankChange, pr.DefensiveRankWithinTeam),
		pr.entry(football.PowerRankingCreativity, pr.CreativityScore, pr.CreativityRank, pr.CreativityRankChange, pr.CreativityRankWithinTeam),
	)
}

func (pr PowerRankingPlayerResponse) goalkeeperEntries() []football.PowerRankingEntry {
	return pr.entries(
		pr.entry(football.PowerRankingInPossession, pr.InPossessionScore, pr.InPossessionRank, pr.InPossessionRankChange, nil),
		pr.entry(football.PowerRankingDefendingTheGoal, pr.DefendingTheGoalScore, pr.DefendingTheGoalRank, pr.DefendingTheGoalRankChange, nil),
	)
}

// entries drops the categories FIFA sent no score or rank for.
func (pr PowerRankingPlayerResponse) entries(candidates ...*football.PowerRankingEntry) []football.PowerRankingEntry {
	entries := make([]football.PowerRankingEntry, 0, len(candidates))

	for _, candidate := range candidates {
		if candidate != nil {
			entries = append(entries, *candidate)
		}
	}

	return entries
}

func (pr PowerRankingPlayerResponse) entry(category string, score *float64, rank *uint, change *int, withinTeam *uint) *football.PowerRankingEntry {
	if score == nil || rank == nil {
		return nil
	}

	return &football.PowerRankingEntry{
		PlayerID:       pr.PlayerID,
		TeamID:         pr.TeamID,
		Category:       category,
		Score:          *score,
		Rank:           *rank,
		RankChange:     change,
		RankWithinTeam: withinTeam,
	}
}

// teams maps the payload to per-team statistics ordered by team ID. The -1 key
// becomes team 0; a key that is not numeric (the three-letter codes FIFA used
// before 2022) is skipped.
func (sr StatisticsResponse) teams() []football.TeamStatistics {
	teams := make([]football.TeamStatistics, 0, len(sr))

	for key, triples := range sr {
		id, ok := ownerID(key)
		if !ok {
			continue
		}

		teams = append(teams, football.TeamStatistics{TeamID: id, Statistics: mapStatistics(triples)})
	}

	slices.SortFunc(teams, func(a, b football.TeamStatistics) int { return int(a.TeamID) - int(b.TeamID) })

	return teams
}

// players maps the payload to per-player statistics ordered by player ID.
func (sr StatisticsResponse) players() []football.PlayerStatistics {
	players := make([]football.PlayerStatistics, 0, len(sr))

	for key, triples := range sr {
		id, ok := ownerID(key)
		if !ok || id == 0 {
			continue
		}

		players = append(players, football.PlayerStatistics{PlayerID: id, Statistics: mapStatistics(triples)})
	}

	slices.SortFunc(players, func(a, b football.PlayerStatistics) int { return int(a.PlayerID) - int(b.PlayerID) })

	return players
}

// ownerID reads a payload key: a numeric ID, or -1 for the entry that belongs to
// nobody, which is ID 0.
func ownerID(key string) (uint, bool) {
	if key == noOwnerKey {
		return 0, true
	}

	id, err := strconv.ParseUint(key, 10, 0)
	if err != nil {
		return 0, false
	}

	return uint(id), true
}

// mapStatistics maps the triples of one owner, ordered by name. A name that
// appears more than once keeps its largest value (the U20 World Cup carries
// duplicates of TotalDistance), and Possession becomes a percentage.
func mapStatistics(triples []StatisticResponse) []football.Statistic {
	largest := make(map[string]float64, len(triples))

	for _, triple := range triples {
		value := triple.Value
		if triple.Name == possessionName {
			value *= percent
		}

		if current, seen := largest[triple.Name]; !seen || value > current {
			largest[triple.Name] = value
		}
	}

	statistics := make([]football.Statistic, 0, len(largest))
	for name, value := range largest {
		statistics = append(statistics, football.Statistic{Name: name, Value: value})
	}

	slices.SortFunc(statistics, func(a, b football.Statistic) int {
		switch {
		case a.Name < b.Name:
			return -1
		case a.Name > b.Name:
			return 1
		default:
			return 0
		}
	})

	return statistics
}
