package fifa

import (
	"encoding/json"
	"fifa-dataset/pkg/competition"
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

func (c Client) GetCompetition(competitionID uint) (competition.Competition, error) {
	url := fmt.Sprintf("%s/competitions/%d", c.BasePath, competitionID)

	var cr CompetitionResponse
	if err := c.doGet(url, &cr); err != nil {
		return competition.Competition{}, err
	}

	return cr.ToDomain(), nil
}

func (c Client) GetSeason(seasonID uint) (competition.Season, error) {
	url := fmt.Sprintf("%s/seasons/%d", c.BasePath, seasonID)

	var season SeasonResponse
	if err := c.doGet(url, &season); err != nil {
		return competition.Season{}, err
	}

	return season.ToDomain(), nil
}

func (c Client) GetSquads(competitionID, seasonID uint) ([]competition.Squad, error) {
	url := fmt.Sprintf("%s/teams/squads/all/%d/%d", c.BasePath, competitionID, seasonID)

	var response SearchResponse[SquadsResponse]
	if err := c.doGet(url, &response); err != nil {
		return nil, err
	}

	return response.Results.ToDomain(), nil
}

func (c Client) GetTeam(teamID uint) (competition.Team, error) {
	url := fmt.Sprintf("%s/teams/%d", c.BasePath, teamID)

	var team TeamResponse
	if err := c.doGet(url, &team); err != nil {
		return competition.Team{}, err
	}

	return team.ToDomain(), nil
}

func (c Client) GetStages(seasonID uint) ([]competition.Stage, error) {
	url := fmt.Sprintf("%s/stages?idSeason=%d", c.BasePath, seasonID)

	var response SearchResponse[StagesResponse]
	if err := c.doGet(url, &response); err != nil {
		return nil, err
	}

	return response.Results.ToDomain(), nil
}

func (c Client) GetGroups(seasonID uint) ([]competition.Group, error) {
	url := fmt.Sprintf("%s/competitiongroups?idSeason=%d", c.BasePath, seasonID)

	var response SearchResponse[GroupsResponse]
	if err := c.doGet(url, &response); err != nil {
		return nil, err
	}

	return response.Results.ToDomain(), nil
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
