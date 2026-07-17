package fifa

import (
	"encoding/json"
	"fifa-dataset/pkg/football"
	"fmt"
	"net/http"
	"strconv"
)

type (
	Client struct {
		BasePath string
	}

	LocalizedString []struct {
		Locale      string `json:"Locale"`
		Description string `json:"Description"`
	}

	SearchResponse[T any] struct {
		ContinuationToken string `json:"ContinuationToken"`
		Results           T      `json:"Results"`
	}
)

func NewClient(basePath string) *Client {
	return &Client{
		BasePath: basePath,
	}
}

func (c Client) GetCompetition(competitionID uint) (football.Competition, error) {
	url := fmt.Sprintf("%s/competitions/%d", c.BasePath, competitionID)

	var cr CompetitionResponse
	if err := c.doGet(url, &cr); err != nil {
		return football.Competition{}, err
	}

	return cr.ToDomain(), nil
}

func (c Client) GetSeason(seasonID uint) (football.Season, error) {
	url := fmt.Sprintf("%s/seasons/%d", c.BasePath, seasonID)

	var season SeasonResponse
	if err := c.doGet(url, &season); err != nil {
		return football.Season{}, err
	}

	return season.ToDomain(), nil
}

func (c Client) GetSquads(competitionID, seasonID uint) ([]football.Squad, error) {
	url := fmt.Sprintf("%s/teams/squads/all/%d/%d", c.BasePath, competitionID, seasonID)

	var response SearchResponse[SquadsResponse]
	if err := c.doGet(url, &response); err != nil {
		return nil, err
	}

	return response.Results.ToDomain(), nil
}

func (c Client) GetTeam(teamID uint) (football.Team, error) {
	url := fmt.Sprintf("%s/teams/%d", c.BasePath, teamID)

	var team TeamResponse
	if err := c.doGet(url, &team); err != nil {
		return football.Team{}, err
	}

	return team.ToDomain(), nil
}

func (c Client) GetStagesBySeasonID(seasonID uint) ([]football.Stage, error) {
	url := fmt.Sprintf("%s/stages?idSeason=%d", c.BasePath, seasonID)

	var response SearchResponse[StagesResponse]
	if err := c.doGet(url, &response); err != nil {
		return nil, err
	}

	return response.Results.ToDomain(), nil
}

func (c Client) GetGroupsBySeasonID(seasonID uint) ([]football.Group, error) {
	url := fmt.Sprintf("%s/competitiongroups?idSeason=%d", c.BasePath, seasonID)

	var response SearchResponse[GroupsResponse]
	if err := c.doGet(url, &response); err != nil {
		return nil, err
	}

	return response.Results.ToDomain(), nil
}

func (c Client) GetStadiumsBySeasonID(seasonID uint) ([]football.Stadium, error) {
	url := fmt.Sprintf("%s/stadiums/season/%d", c.BasePath, seasonID)

	var response SearchResponse[StadiumsResponse]
	if err := c.doGet(url, &response); err != nil {
		return nil, err
	}

	return response.Results.ToDomain(), nil
}

func (c Client) GetReferees(seasonID uint) ([]football.Referee, error) {
	url := fmt.Sprintf("%s/seasonreferees/season/%d", c.BasePath, seasonID)

	var response SearchResponse[RefereesResponse]
	if err := c.doGet(url, &response); err != nil {
		return nil, err
	}

	return response.Results.ToDomain(), nil
}

func (c Client) GetCountries() ([]football.Country, error) {
	url := fmt.Sprintf("%s/countries?count=200", c.BasePath)

	var response SearchResponse[CountriesResponse]
	if err := c.doGet(url, &response); err != nil {
		return nil, err
	}

	return response.Results.ToDomain(), nil
}

func (c Client) GetCountry(countryCode string) (football.Country, error) {
	url := fmt.Sprintf("%s/countries/%s", c.BasePath, countryCode)

	var country CountryResponse
	if err := c.doGet(url, &country); err != nil {
		return football.Country{}, err
	}

	return country.ToDomain(), nil
}

func (c Client) GetCity(cityID uint) (football.City, error) {
	url := fmt.Sprintf("%s/cities/id/%d", c.BasePath, cityID)

	var city CityResponse
	if err := c.doGet(url, &city); err != nil {
		return football.City{}, err
	}

	return city.ToDomain(), nil
}

func (c Client) GetMatchesBySeasonID(seasonID uint) ([]football.Match, error) {
	url := fmt.Sprintf("%s/calendar/matches?idSeason=%d", c.BasePath, seasonID)

	var response SearchResponse[MatchesResponse]
	if err := c.doGet(url, &response); err != nil {
		return nil, err
	}

	return response.Results.ToDomain(), nil
}

func (c Client) GetConfederations() ([]football.Confederation, error) {
	url := fmt.Sprintf("%s/confederations", c.BasePath)

	var response SearchResponse[ConfederationsResponse]
	if err := c.doGet(url, &response); err != nil {
		return nil, err
	}

	return response.Results.ToDomain(), nil
}

func (c Client) GetStatsByCompetitionID(competitionID uint) (football.CompetitionStats, error) {
	url := fmt.Sprintf("%s/competitionstatistics/competition/%d", c.BasePath, competitionID)

	var response CompetitionStatsResponse
	if err := c.doGet(url, &response); err != nil {
		return football.CompetitionStats{}, err
	}

	return response.ToDomain(), nil
}

func (c Client) GetMatchTimeline(matchID uint) (football.MatchDetails, error) {
	url := fmt.Sprintf("%s/timelines/%d", c.BasePath, matchID)

	var response MatchTimelineResponse
	if err := c.doGet(url, &response); err != nil {
		return football.MatchDetails{}, err
	}

	return response.ToDomain(), nil
}

func (c Client) doGet(url string, output any) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}

	defer func() {
		_ = resp.Body.Close()
	}()

	if err := json.NewDecoder(resp.Body).Decode(output); err != nil {
		return err
	}

	return nil
}

func (l LocalizedString) Value() string {
	if len(l) == 0 {
		return ""
	}

	return l[0].Description
}

func stringToUint(value string) uint {
	v, _ := strconv.Atoi(value)
	return uint(v)
}

func stringPtrToUintPtr(value *string) *uint {
	if value == nil {
		return nil
	}

	return new(stringToUint(*value))
}
