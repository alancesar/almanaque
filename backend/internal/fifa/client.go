// Package fifa is the transport layer for FIFA's public API
// (https://api.fifa.com/api/v3). It owns everything FIFA-API-shaped — URL
// building, the PascalCase *Response types and FIFA's JSON quirks — and hands
// the rest of the program clean pkg/football entities through each response
// type's ToDomain method.
//
// Endpoint shapes come from docs/swagger_v1.json, verified against the live
// API. FIFA's spec is stale in places — nullable fields and required query
// parameters especially — so where the two disagree, the method's doc comment
// says which one this client follows.
package fifa

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"almanaque/pkg/apperr"
	"almanaque/pkg/football"
)

const (
	defaultTimeout = 30 * time.Second

	// seasonPlayersPageSize and seasonCoachesPageSize are above the largest list
	// seen (831 players, 181 coaches), so one page holds the season.
	seasonPlayersPageSize = 1000
	seasonCoachesPageSize = 500
)

type (
	// Client is a read-only client for FIFA's public API. It needs no
	// credentials: every endpoint used here is public. The zero value is not
	// usable — build one with NewClient.
	Client struct {
		// BasePath is the API root each URL is built on, with no trailing
		// slash: "https://api.fifa.com/api/v3" in production, an httptest
		// server's URL in tests.
		BasePath   string
		httpClient *http.Client
	}

	// LocalizedString is FIFA's shape for translated text: one
	// {Locale, Description} pair per available language. Use Value to read it.
	//
	// Not every text field is localized. Country.Name and City.Name are plain
	// strings while their Alias is a LocalizedString — check the payload
	// rather than assuming.
	LocalizedString []struct {
		Locale      string `json:"Locale"`
		Description string `json:"Description"`
	}

	// SearchResponse is the envelope FIFA wraps every list endpoint's results
	// in.
	//
	// Only the first page is ever read. FIFA paginates by having the caller
	// echo ContinuationToken back in an "x-mdp-continuation-token" request
	// header, which doGet does not send. Endpoints taking a count query
	// parameter can raise the page size instead, which is how GetCountries
	// gets the whole list in one request.
	SearchResponse[T any] struct {
		// ContinuationToken is FIFA's cursor for the next page. It is decoded
		// but never sent back, so it has no effect.
		ContinuationToken string `json:"ContinuationToken"`
		// Results holds this page's elements.
		Results []T `json:"Results"`
	}

	// StatsResponse is the envelope FIFA wraps seasonal player ranking
	// endpoints in (topscorers, topattempts, topcards, topsaver).
	StatsResponse[T any] struct {
		IDSeason        string `json:"IdSeason"`
		PlayerStatsList []T    `json:"PlayerStatsList"`
	}

	// StatusError is the error a Client method returns when FIFA answers with
	// a status outside 2xx. Use errors.As to tell a 404 from a 5xx.
	StatusError struct {
		// StatusCode is the HTTP status FIFA responded with.
		StatusCode int
		// URL is the request URL that produced it.
		URL string
	}
)

// NewClient returns a Client rooted at basePath, which should be an API root
// with no trailing slash (e.g. "https://api.fifa.com/api/v3"). When transport
// is nil, it falls back to http.DefaultTransport.
func NewClient(basePath string, transport http.RoundTripper) *Client {
	if transport == nil {
		transport = http.DefaultTransport
	}

	return &Client{
		BasePath:   basePath,
		httpClient: &http.Client{Timeout: defaultTimeout, Transport: transport},
	}
}

// GetCompetition returns a competition — its name and the gender that plays it.
//
// GET /competitions/{idCompetition}. Competition 17 is the FIFA World Cup.
func (c Client) GetCompetition(ctx context.Context, competitionID uint) (football.Competition, error) {
	url := fmt.Sprintf("%s/competitions/%d", c.BasePath, competitionID)

	var cr CompetitionResponse
	if err := c.doGet(ctx, url, &cr); err != nil {
		return football.Competition{}, err
	}

	return cr.ToDomain(), nil
}

// GetCompetitions returns FIFA's field-football competitions (type=3 for FIFA,
// footballType=0 for Football). Non-numeric competition IDs are dropped during
// mapping.
//
// GET /competitions/all?type=3&footballType=0&count=500. FIFA currently returns
// 28 entries in one page.
func (c Client) GetCompetitions(ctx context.Context) ([]football.Competition, error) {
	url := c.BasePath + "/competitions/all?type=3&footballType=0&count=500"

	var response SearchResponse[CompetitionResponse]
	if err := c.doGet(ctx, url, &response); err != nil {
		return nil, err
	}

	return CompetitionsResponse(response.Results).ToDomain(), nil
}

// GetSeason returns a single edition of a competition — the 2026 World Cup
// (season 285023) rather than the World Cup itself.
//
// GET /seasons/{idSeason}. FIFA answers a body of `null` for a season it lists
// in the statistics but has no details for yet (the 2030 World Cup); that is
// reported as apperr.ErrRecordNotFound, never as an empty season.
func (c Client) GetSeason(ctx context.Context, seasonID uint) (football.Season, error) {
	url := fmt.Sprintf("%s/seasons/%d", c.BasePath, seasonID)

	var season SeasonResponse
	if err := c.doGet(ctx, url, &season); err != nil {
		return football.Season{}, err
	}

	if season.IDSeason == "" {
		return football.Season{}, apperr.ErrRecordNotFound
	}

	return season.ToDomain(), nil
}

// GetSquads returns every participating team's squad for a competition and
// season, each with its player list.
//
// GET /teams/squads/all/{idCompetition}/{idSeason}. Players replaced during the
// season are left out: FIFA's includeReplacedPlayers defaults to false and this
// client does not set it. Returns the first page only (see SearchResponse).
func (c Client) GetSquads(ctx context.Context, competitionID, seasonID uint) ([]football.Squad, error) {
	url := fmt.Sprintf("%s/teams/squads/all/%d/%d", c.BasePath, competitionID, seasonID)

	var response SearchResponse[SquadResponse]
	if err := c.doGet(ctx, url, &response); err != nil {
		return nil, err
	}

	return mapSlice[football.Squad](response.Results), nil
}

// GetPlayerPhotos returns the picture of every player of a season that FIFA has
// one for, the source of the photo URL and its GUID.
//
// GET /players/seasons/{idSeason}?count=1000. The default page holds fewer
// players than the 2022 World Cup's 831, so the page size is raised the way
// GetCountries does; the list has no continuation token at that size. Only the
// men's 2022 and 2026 World Cups (of every men's edition) and the women's 2023
// carry pictures, the others come back as an empty slice.
func (c Client) GetPlayerPhotos(ctx context.Context, seasonID uint) ([]football.PlayerPhoto, error) {
	url := fmt.Sprintf("%s/players/seasons/%d?count=%d", c.BasePath, seasonID, seasonPlayersPageSize)

	var response SearchResponse[SeasonPlayerResponse]
	if err := c.doGet(ctx, url, &response); err != nil {
		return nil, err
	}

	return SeasonPlayersResponse(response.Results).ToDomain(), nil
}

// GetCoaches returns the coaches of a season, managers and assistants, each
// with the team they work for.
//
// GET /coaches/season/{idSeason}?count=500. The 2026 World Cup lists 181 and the
// page size is raised for the same reason as in GetPlayerPhotos. An edition FIFA
// has nothing for comes back as an empty slice.
func (c Client) GetCoaches(ctx context.Context, seasonID uint) ([]football.Coach, error) {
	url := fmt.Sprintf("%s/coaches/season/%d?count=%d", c.BasePath, seasonID, seasonCoachesPageSize)

	var response SearchResponse[TeamCoachResponse]
	if err := c.doGet(ctx, url, &response); err != nil {
		return nil, err
	}

	coaches := make([]football.Coach, len(response.Results))
	for i, coach := range response.Results {
		coaches[i] = coach.ToDomain(seasonID)
	}

	return coaches, nil
}

// GetTeam returns a team — club or national side.
//
// GET /teams/{idTeam}. Team 1903518 is América, 1884426 is Palmeiras.
func (c Client) GetTeam(ctx context.Context, teamID uint) (football.Team, error) {
	url := fmt.Sprintf("%s/teams/%d", c.BasePath, teamID)

	var team TeamResponse
	if err := c.doGet(ctx, url, &team); err != nil {
		return football.Team{}, err
	}

	return team.ToDomain(), nil
}

// GetPlayer returns a single player, the fallback for one the squads endpoint
// omits but a match or a ranking references.
//
// GET /players/{idPlayer}. Player 58666 (Szerfke, Poland 1938) is one the squads
// miss. FIFA answers an unknown ID with 200 and a bare null, which comes back as
// apperr.ErrRecordNotFound.
func (c Client) GetPlayer(ctx context.Context, playerID uint) (football.Player, error) {
	url := fmt.Sprintf("%s/players/%d", c.BasePath, playerID)

	var response *PlayerResponse
	if err := c.doGet(ctx, url, &response); err != nil {
		return football.Player{}, err
	}

	if response == nil {
		return football.Player{}, fmt.Errorf("%w: player_id %d", apperr.ErrRecordNotFound, playerID)
	}

	return response.ToDomain(), nil
}

// GetStagesBySeasonID returns a season's stages — group stage, round of 32, up
// to the final. Sort by Stage.Order to get them in playing order.
//
// GET /stages?idSeason={seasonID}. Returns the first page only (see
// SearchResponse), though a season has few enough stages that one page holds
// them all — the 2026 World Cup has 7.
func (c Client) GetStagesBySeasonID(ctx context.Context, seasonID uint) ([]football.Stage, error) {
	url := fmt.Sprintf("%s/stages?idSeason=%d", c.BasePath, seasonID)

	var response SearchResponse[StageResponse]
	if err := c.doGet(ctx, url, &response); err != nil {
		return nil, err
	}

	return mapSlice[football.Stage](response.Results), nil
}

// GetGroupsBySeasonID returns a season's groups (Group A, Group B, ...), each
// pointing back at the stage it belongs to.
//
// GET /competitiongroups?idSeason={seasonID}. Swagger and the live API diverge
// here, and this follows the live API: the spec marks all four of
// idCompetition, idSeason, idStage and idGroup required and documents a single
// CompetitionGroup as the response. In practice the endpoint wants at least one
// of them rather than all four — idSeason on its own is enough — and answers
// with the usual paged envelope. Returns the first page only (see
// SearchResponse).
func (c Client) GetGroupsBySeasonID(ctx context.Context, seasonID uint) ([]football.Group, error) {
	url := fmt.Sprintf("%s/competitiongroups?idSeason=%d", c.BasePath, seasonID)

	var response SearchResponse[GroupResponse]
	if err := c.doGet(ctx, url, &response); err != nil {
		return nil, err
	}

	return mapSlice[football.Group](response.Results), nil
}

// GetStadiumsBySeasonID returns the stadiums hosting a season's matches.
//
// GET /stadiums/season/{idSeason}. Returns the first page only (see
// SearchResponse).
func (c Client) GetStadiumsBySeasonID(ctx context.Context, seasonID uint) ([]football.Stadium, error) {
	url := fmt.Sprintf("%s/stadiums/season/%d", c.BasePath, seasonID)

	var response SearchResponse[StadiumResponse]
	if err := c.doGet(ctx, url, &response); err != nil {
		return nil, err
	}

	return mapSlice[football.Stadium](response.Results), nil
}

// GetReferees returns the match officials appointed to a season — main
// referees, assistants and VAR crew alike, told apart by Referee.Role.
//
// GET /seasonreferees/season/{idSeason}. The swagger describes the path
// parameter as an association ID; it is the season ID. A season with no
// appointments yet returns an empty list rather than an error, which is what
// season 285023 (2026) still does — use 255711 (Qatar 2022) to get data.
func (c Client) GetReferees(ctx context.Context, seasonID uint) ([]football.Referee, error) {
	url := fmt.Sprintf("%s/seasonreferees/season/%d", c.BasePath, seasonID)

	var response SearchResponse[RefereeResponse]
	if err := c.doGet(ctx, url, &response); err != nil {
		return nil, err
	}

	return mapSlice[football.Referee](response.Results), nil
}

// GetCountries returns FIFA's country list.
//
// GET /countries?count=300. FIFA currently has 235 countries; 300 raises the
// default page size well past that so the list arrives in one response,
// since this client does not follow continuation tokens (see
// SearchResponse). A previous count=200 silently truncated the alphabetical
// tail of the list (everything from "SUI" on).
func (c Client) GetCountries(ctx context.Context) ([]football.Country, error) {
	url := c.BasePath + "/countries?count=300"

	var response SearchResponse[CountryResponse]
	if err := c.doGet(ctx, url, &response); err != nil {
		return nil, err
	}

	return mapSlice[football.Country](response.Results), nil
}

// GetCountry returns a country by its FIFA country code — the value carried in
// Country.CountryCode, e.g. "BRA".
//
// GET /countries/{countryCode}. The swagger calls this an ISO code, but it is
// FIFA's own IDCountry; Country exposes the real ISO 3166 codes separately as
// ISO2Code and ISO3Code.
func (c Client) GetCountry(ctx context.Context, countryCode string) (football.Country, error) {
	url := fmt.Sprintf("%s/countries/%s", c.BasePath, countryCode)

	var country CountryResponse
	if err := c.doGet(ctx, url, &country); err != nil {
		return football.Country{}, err
	}

	return country.ToDomain(), nil
}

// GetCity returns a city — the one a Stadium sits in, reached through
// Stadium.CityID.
//
// GET /cities/id/{cityId}.
func (c Client) GetCity(ctx context.Context, cityID uint) (football.City, error) {
	url := fmt.Sprintf("%s/cities/id/%d", c.BasePath, cityID)

	var city CityResponse
	if err := c.doGet(ctx, url, &city); err != nil {
		return football.City{}, err
	}

	return city.ToDomain(), nil
}

// GetMatchesBySeasonID returns a season's match calendar, played and scheduled
// alike — Match.MatchStatus tells them apart.
//
// GET /calendar/matches?idSeason={seasonID}&count=500. The count is FIFA's
// maximum, raising a default page size of 50 that would otherwise cut the 2026
// World Cup's 104-match season off inside the group stage — the calendar is
// chronological, so the knockout rounds go last. A season of more than 500
// matches would still truncate, since this client does not follow continuation
// tokens (see SearchResponse).
func (c Client) GetMatchesBySeasonID(ctx context.Context, seasonID uint) ([]football.Match, error) {
	url := fmt.Sprintf("%s/calendar/matches?idSeason=%d&count=500", c.BasePath, seasonID)

	var response SearchResponse[MatchResponse]
	if err := c.doGet(ctx, url, &response); err != nil {
		return nil, err
	}

	return mapSlice[football.Match](response.Results), nil
}

// GetConfederations returns FIFA's six confederations (AFC, CAF, CONCACAF,
// CONMEBOL, OFC, UEFA).
//
// GET /confederations. The endpoint takes no count parameter; the six fit in
// one page.
func (c Client) GetConfederations(ctx context.Context) ([]football.Confederation, error) {
	url := c.BasePath + "/confederations"

	var response SearchResponse[ConfederationResponse]
	if err := c.doGet(ctx, url, &response); err != nil {
		return nil, err
	}

	return mapSlice[football.Confederation](response.Results), nil
}

// GetStatsByCompetitionID returns aggregate statistics for every season of a
// competition — goals per match, attendance, cards per match and so on.
//
// GET /competitionstatistics/competition/{idCompetition}. Answers with a bare
// object, not the paged envelope.
func (c Client) GetStatsByCompetitionID(ctx context.Context, competitionID uint) (football.CompetitionStats, error) {
	url := fmt.Sprintf("%s/competitionstatistics/competition/%d", c.BasePath, competitionID)

	var response CompetitionStatsResponse
	if err := c.doGet(ctx, url, &response); err != nil {
		return football.CompetitionStats{}, err
	}

	return response.ToDomain(), nil
}

// GetStandings returns the table of a group or league stage, one line per team
// with its group.
//
// GET /standings/season/{idSeason}/stage/{idStage}?count=500. The count lifts a
// page size that would cut a stage with many groups short; this client does
// not follow continuation tokens (see SearchResponse). A stage that is not a
// group or league stage has no table.
func (c Client) GetStandings(ctx context.Context, seasonID, stageID uint) ([]football.Standing, error) {
	url := fmt.Sprintf("%s/standings/season/%d/stage/%d?count=500", c.BasePath, seasonID, stageID)

	var response SearchResponse[StandingResponse]
	if err := c.doGet(ctx, url, &response); err != nil {
		return nil, err
	}

	return mapSlice[football.Standing](response.Results), nil
}

// GetQualifiedTeams returns the teams FIFA lists as qualified for a season,
// before any match names them.
//
// GET /teamsqualified/season/{idSeason}. Women's World Cup 2027 (289120) lists
// 29 of its 32 teams. A season with no list answers with an empty page.
func (c Client) GetQualifiedTeams(ctx context.Context, seasonID uint) ([]football.QualifiedTeam, error) {
	url := fmt.Sprintf("%s/teamsqualified/season/%d?count=500", c.BasePath, seasonID)

	var response SearchResponse[QualifiedTeamResponse]
	if err := c.doGet(ctx, url, &response); err != nil {
		return nil, err
	}

	return mapSlice[football.QualifiedTeam](response.Results), nil
}

// GetThirdPlaceStandings returns the ranking of the third-placed teams of a
// season's groups, best first: Position is the rank in that ranking, and the
// qualification status says which of them go through.
//
// GET /groupstanding/third/{idSeason}. Only editions where the best third-placed
// teams advance have it (the 2026 World Cup lists 12); any other answers with an
// empty list. Same lines as GetStandings, so it reuses StandingResponse.
func (c Client) GetThirdPlaceStandings(ctx context.Context, seasonID uint) ([]football.Standing, error) {
	url := fmt.Sprintf("%s/groupstanding/third/%d", c.BasePath, seasonID)

	var response SearchResponse[StandingResponse]
	if err := c.doGet(ctx, url, &response); err != nil {
		return nil, err
	}

	return mapSlice[football.Standing](response.Results), nil
}

// GetBroadcasts returns the channels that show a season's matches in one
// country, one entry per match and channel; countryCode is FIFA's three-letter
// code ("BRA").
//
// GET /watch/season/{idSeason}/{idCountry}. The route without a country is 8.6 MB
// for all 85 countries and ignores query filters; with one it is about 97 KB
// (BRA, 2026). A season or country FIFA lists nothing for answers 200 with a
// bare null, which comes back as an empty list.
func (c Client) GetBroadcasts(ctx context.Context, seasonID uint, countryCode string) ([]football.Broadcast, error) {
	url := fmt.Sprintf("%s/watch/season/%d/%s", c.BasePath, seasonID, countryCode)

	var response BroadcastsResponse
	if err := c.doGet(ctx, url, &response); err != nil {
		return nil, err
	}

	return response.ToDomain(), nil
}

// GetTopScorers returns a season's scoring table: FIFA's own count of goals
// (shootout kicks left out) and assists per player.
//
// GET /topseasonplayerstatistics/season/{idSeason}/topscorers. Answers with a
// bare object, not the paged envelope. Qatar 2022 (255711) has 117 scorers,
// Mbappé first with 8.
func (c Client) GetTopScorers(ctx context.Context, seasonID uint) ([]football.TopScorer, error) {
	url := fmt.Sprintf("%s/topseasonplayerstatistics/season/%d/topscorers", c.BasePath, seasonID)

	var response StatsResponse[TopScorerResponse]
	if err := c.doGet(ctx, url, &response); err != nil {
		return nil, err
	}

	return mapPlayerStats[football.TopScorer](response), nil
}

// GetTopAttempts returns a season's attempts table per player.
//
// GET /topseasonplayerstatistics/season/{idSeason}/topattempts. Answers with a
// bare object, or JSON null for editions without attempts tracking (2014 and
// earlier), which decodes to an empty slice.
func (c Client) GetTopAttempts(ctx context.Context, seasonID uint) ([]football.TopAttempt, error) {
	url := fmt.Sprintf("%s/topseasonplayerstatistics/season/%d/topattempts", c.BasePath, seasonID)

	var response StatsResponse[TopAttemptResponse]
	if err := c.doGet(ctx, url, &response); err != nil {
		return nil, err
	}

	return mapPlayerStats[football.TopAttempt](response), nil
}

// GetTopCards returns a season's disciplinary cards table per player.
//
// GET /topseasonplayerstatistics/season/{idSeason}/topcards. Answers with a
// bare object across all World Cup editions.
func (c Client) GetTopCards(ctx context.Context, seasonID uint) ([]football.TopCard, error) {
	url := fmt.Sprintf("%s/topseasonplayerstatistics/season/%d/topcards", c.BasePath, seasonID)

	var response StatsResponse[TopCardResponse]
	if err := c.doGet(ctx, url, &response); err != nil {
		return nil, err
	}

	return mapPlayerStats[football.TopCard](response), nil
}

// GetTopSavers returns a season's goalkeeper saves table.
//
// GET /topseasonplayerstatistics/season/{idSeason}/topsaver. Answers with a
// bare object, or JSON null for editions without saves tracking (2014 and
// earlier), which decodes to an empty slice.
func (c Client) GetTopSavers(ctx context.Context, seasonID uint) ([]football.TopSaver, error) {
	url := fmt.Sprintf("%s/topseasonplayerstatistics/season/%d/topsaver", c.BasePath, seasonID)

	var response StatsResponse[TopSaverResponse]
	if err := c.doGet(ctx, url, &response); err != nil {
		return nil, err
	}

	return mapPlayerStats[football.TopSaver](response), nil
}

// GetSeasonChampionID returns the ID of the team that won the season, or nil
// while it has none (a season in progress, or an old edition without a bracket
// winner).
//
// GET /seasonbracket/season/{idSeason}. Only the bracket's Winner is read.
func (c Client) GetSeasonChampionID(ctx context.Context, seasonID uint) (*uint, error) {
	url := fmt.Sprintf("%s/seasonbracket/season/%d", c.BasePath, seasonID)

	var response SeasonBracketResponse
	if err := c.doGet(ctx, url, &response); err != nil {
		return nil, err
	}

	return response.ChampionID(), nil
}

// GetSeasonAwards returns the awards a season gave to players: Golden Ball,
// Golden Boot, Golden Glove, Young Player and their silver and bronze
// versions, where FIFA has them.
//
// GET /award/season/{idSeason}?count=100. Team awards and final standings come
// in the same payload and are dropped. FIFA has no Young Player award for 2022
// and 2026, no Golden Ball before 1978 and no Golden Glove before 2010.
func (c Client) GetSeasonAwards(ctx context.Context, seasonID uint) ([]football.SeasonAward, error) {
	url := fmt.Sprintf("%s/award/season/%d?count=100", c.BasePath, seasonID)

	var response SearchResponse[AwardResponse]
	if err := c.doGet(ctx, url, &response); err != nil {
		return nil, err
	}

	return AwardsResponse(response.Results).ToDomain(seasonID), nil
}

// GetMatchTimeline returns the penalties and real assists of a match, taken
// from its event-by-event timeline. The rest of the timeline (passes,
// throw-ins, cards, substitutions) is dropped: cards and substitutions already
// come from GetMatchDetails.
//
// GET /timelines/{idMatch}. Answers with a bare object, not the paged envelope.
// Match 400128145 (the Qatar 2022 final) has penalties in play and a shootout
// with saved and off-target kicks.
func (c Client) GetMatchTimeline(ctx context.Context, matchID uint) (football.MatchTimeline, error) {
	url := fmt.Sprintf("%s/timelines/%d", c.BasePath, matchID)

	var response MatchTimelineResponse
	if err := c.doGet(ctx, url, &response); err != nil {
		return football.MatchTimeline{}, err
	}

	return response.ToDomain(), nil
}

// GetMatchDetails returns comprehensive details about a match including teams,
// coaches, players, officials, stadium, weather, and possession stats.
//
// GET /live/football/{idMatch}. Answers with a bare object, not the paged envelope.
func (c Client) GetMatchDetails(ctx context.Context, matchID uint) (football.MatchDetails, error) {
	url := fmt.Sprintf("%s/live/football/%d", c.BasePath, matchID)

	var response MatchDetailsResponse
	if err := c.doGet(ctx, url, &response); err != nil {
		return football.MatchDetails{}, err
	}

	return response.ToDomain(), nil
}

// Value returns the first translation's text, or "" when FIFA sent none.
// Requests go out without a language parameter, which FIFA answers with English
// only, so the first entry is the English one.
func (l LocalizedString) Value() string {
	if len(l) == 0 {
		return ""
	}

	return l[0].Description
}

// Error implements the error interface.
func (e *StatusError) Error() string {
	return fmt.Sprintf("fifa: GET %s: unexpected status %d", e.URL, e.StatusCode)
}

// GetInternationalMatches returns every match between two national teams,
// newest first, with names in Brazilian Portuguese: the competitions go far
// beyond the stored ones, so nothing here could translate them.
//
// GET /internationalMatches/headtohead/{teamA}/{teamB}/matches. Without
// includeInheritance, the matches of a team that no longer exists are missing
// (West Germany's for Germany). Youth teams and unknown IDs answer an empty list.
func (c Client) GetInternationalMatches(ctx context.Context, teamAID, teamBID uint) ([]football.InternationalMatch, error) {
	url := fmt.Sprintf("%s/internationalMatches/headtohead/%d/%d/matches?includeInheritance=true&language=pt", c.BasePath, teamAID, teamBID)

	var response InternationalMatchesResponse
	if err := c.doGet(ctx, url, &response); err != nil {
		return nil, err
	}

	return mapSlice[football.InternationalMatch](response.Matches), nil
}

// GetApprovedRankings returns the latest approved FIFA world ranking of the
// national football teams of gender, best first. The lines carry no
// publication date: GetRankingPublication has it.
//
// GET /fifarankings/rankings/approved. sportType must be 0 (football): with 1
// FIFA answers the futsal ranking, empty or 400. count raises the page size to
// hold every team (205 for women) in the one request.
func (c Client) GetApprovedRankings(ctx context.Context, gender football.Gender) ([]football.TeamRanking, error) {
	url := fmt.Sprintf("%s/fifarankings/rankings/approved?gender=%d&sportType=0&count=400", c.BasePath, gender)

	var response SearchResponse[RankingResponse]
	if err := c.doGet(ctx, url, &response); err != nil {
		return nil, err
	}

	return mapSlice[football.TeamRanking](response.Results), nil
}

// GetRankingPublication returns the official date of the latest visible
// publication of the world ranking of gender: what GetApprovedRankings is the
// ranking of. A gender with no visible publication returns
// apperr.ErrRecordNotFound.
//
// GET /rankingschedules/all, the path without "fifarankings": that one answers
// 404. Newest first; a schedule whose VisibilityDate is still ahead is not the
// approved ranking yet.
func (c Client) GetRankingPublication(ctx context.Context, gender football.Gender) (time.Time, error) {
	url := fmt.Sprintf("%s/rankingschedules/all?gender=%d&type=0&count=5", c.BasePath, gender)

	var response SearchResponse[RankingScheduleResponse]
	if err := c.doGet(ctx, url, &response); err != nil {
		return time.Time{}, err
	}

	for _, schedule := range response.Results {
		if !schedule.VisibilityDate.After(time.Now()) {
			return schedule.OfficialDate, nil
		}
	}

	return time.Time{}, apperr.ErrRecordNotFound
}

// doGet fetches url and decodes the JSON body into output. A status outside
// 2xx returns a *StatusError without touching output.
func (c Client) doGet(ctx context.Context, url string, output any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return err
	}

	httpClient := c.httpClient
	if httpClient == nil {
		httpClient = http.DefaultClient
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}

	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return &StatusError{StatusCode: resp.StatusCode, URL: url}
	}

	if err := json.NewDecoder(resp.Body).Decode(output); err != nil {
		return err
	}

	return nil
}

// stringToUint converts one of FIFA's stringly-typed numeric IDs ("400098290")
// into the uint the domain expects. Anything that does not parse — including
// FIFA's empty string for an absent ID — becomes 0.
func stringToUint(value string) uint {
	v, _ := strconv.Atoi(value)
	return uint(v)
}

// stringPtrToUintPtr is stringToUint for FIFA's optional string IDs, such as a
// match's Winner or a booking's IDPlayer. nil survives as nil, so an
// absent ID stays distinguishable from ID 0.
func stringPtrToUintPtr(value *string) *uint {
	if value == nil {
		return nil
	}

	return new(stringToUint(*value))
}

// stringPtrToUint is stringToUint for an optional ID where nil can only mean
// absent, such as a timeline event's IDTeam on an event that always has a
// team. nil becomes 0, the same as an empty string does.
func stringPtrToUint(value *string) uint {
	if value == nil {
		return 0
	}

	return stringToUint(*value)
}

// stringToUintPtr is stringToUint for a FIFA field that is always a string
// (never JSON null) but represents an absent ID as "" — e.g. an old match's
// unrecorded incoming substitute. "" becomes nil so it stays distinguishable
// from ID 0, the same way stringPtrToUintPtr does for fields that are
// genuinely nullable at the JSON level.
func stringToUintPtr(value string) *uint {
	if value == "" {
		return nil
	}

	return new(stringToUint(value))
}

func mapSlice[D any, R interface{ ToDomain() D }](items []R) []D {
	out := make([]D, len(items))
	for i, item := range items {
		out[i] = item.ToDomain()
	}

	return out
}

func mapIndexed[D any, R interface{ ToDomain(order uint) D }](items []R) []D {
	out := make([]D, len(items))
	for i, item := range items {
		out[i] = item.ToDomain(uint(i))
	}

	return out
}

func mapPlayerStats[D any, R interface{ ToDomain(seasonID uint) D }](response StatsResponse[R]) []D {
	seasonID := stringToUint(response.IDSeason)

	items := make([]D, len(response.PlayerStatsList))
	for i, item := range response.PlayerStatsList {
		items[i] = item.ToDomain(seasonID)
	}

	return items
}
