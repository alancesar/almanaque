package usecase

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"almanaque/pkg/football"
)

const (
	pointsPerWin  = 3
	pointsPerDraw = 1

	finalStageName = "Final"
)

type (
	// TeamHistoryReader reads the played matches and seasons of a competition.
	TeamHistoryReader interface {
		ListTeamMatchResults(ctx context.Context, competitionID uint) ([]football.TeamMatchResult, error)
		ListSeasons(ctx context.Context, competitionID uint) ([]football.SeasonSummary, error)
		// ListSeasonRunnersUp maps a season ID to its runner-up for the
		// editions decided by a final league round instead of a final match;
		// any other edition is absent.
		ListSeasonRunnersUp(ctx context.Context, competitionID uint) (map[uint]uint, error)
	}

	// ListTeamSummaries reads every team's record across a competition.
	ListTeamSummaries struct {
		r TeamHistoryReader
	}

	// GetTeamHistory reads one team's record, edition by edition.
	GetTeamHistory struct {
		r TeamHistoryReader
	}
)

// NewListTeamSummaries wires a ListTeamSummaries from its repository.
func NewListTeamSummaries(r TeamHistoryReader) *ListTeamSummaries {
	return &ListTeamSummaries{
		r: r,
	}
}

// NewGetTeamHistory wires a GetTeamHistory from its repository.
func NewGetTeamHistory(r TeamHistoryReader) *GetTeamHistory {
	return &GetTeamHistory{
		r: r,
	}
}

// Execute returns the record of every team that played the competition, by
// team name.
func (uc ListTeamSummaries) Execute(ctx context.Context, competitionID uint) ([]football.TeamSummary, error) {
	if competitionID == 0 {
		return nil, fmt.Errorf("%w: competition_id is required", football.ErrInvalidInput)
	}

	results, err := uc.r.ListTeamMatchResults(ctx, competitionID)
	if err != nil {
		return nil, err
	}

	seasons, err := uc.r.ListSeasons(ctx, competitionID)
	if err != nil {
		return nil, err
	}

	teams := groupResultsByTeam(results)
	summaries := make([]football.TeamSummary, 0, len(teams))

	for _, group := range teams {
		summaries = append(summaries, summarize(group, seasons))
	}

	slices.SortFunc(summaries, func(a, b football.TeamSummary) int {
		return strings.Compare(a.Name, b.Name)
	})

	return summaries, nil
}

// Execute returns the team's record in the competition with one entry per
// edition it played, newest first, or an error wrapping
// football.ErrRecordNotFound when it never played it.
func (uc GetTeamHistory) Execute(ctx context.Context, teamID, competitionID uint) (football.TeamHistory, error) {
	if competitionID == 0 {
		return football.TeamHistory{}, fmt.Errorf("%w: competition_id is required", football.ErrInvalidInput)
	}

	results, err := uc.r.ListTeamMatchResults(ctx, competitionID)
	if err != nil {
		return football.TeamHistory{}, err
	}

	group := groupResultsByTeam(results)[teamID]
	if len(group) == 0 {
		return football.TeamHistory{}, fmt.Errorf("%w: team_id %d in competition_id %d", football.ErrRecordNotFound, teamID, competitionID)
	}

	seasons, err := uc.r.ListSeasons(ctx, competitionID)
	if err != nil {
		return football.TeamHistory{}, err
	}

	runnersUp, err := uc.r.ListSeasonRunnersUp(ctx, competitionID)
	if err != nil {
		return football.TeamHistory{}, err
	}

	bySeason := make(map[uint][]football.TeamMatchResult)
	for _, result := range group {
		bySeason[result.SeasonID] = append(bySeason[result.SeasonID], result)
	}

	history := football.TeamHistory{TeamSummary: summarize(group, seasons), Seasons: []football.TeamEdition{}}

	// seasons come newest first.
	for _, season := range seasons {
		if matches, ok := bySeason[season.SeasonID]; ok {
			history.Seasons = append(history.Seasons, edition(matches, season, runnersUp[season.SeasonID]))
		}
	}

	return history, nil
}

func groupResultsByTeam(results []football.TeamMatchResult) map[uint][]football.TeamMatchResult {
	teams := make(map[uint][]football.TeamMatchResult)
	for _, result := range results {
		teams[result.Team.TeamID] = append(teams[result.Team.TeamID], result)
	}

	return teams
}

func summarize(results []football.TeamMatchResult, seasons []football.SeasonSummary) football.TeamSummary {
	summary := football.TeamSummary{Team: results[0].Team, TeamRecord: tally(results)}

	played := make(map[uint]bool)
	for _, result := range results {
		played[result.SeasonID] = true
	}

	summary.Editions = uint(len(played))

	for _, season := range seasons {
		if !played[season.SeasonID] || season.Champion == nil || season.Champion.TeamID != summary.TeamID {
			continue
		}

		summary.Titles++

		if year := uint(season.StartDate.Year()); year > summary.LastTitleYear {
			summary.LastTitleYear = year
		}
	}

	return summary
}

// edition builds the team's campaign in one season. runnerUpID is the
// edition's runner-up when it has no final match (see ListSeasonRunnersUp),
// 0 otherwise.
func edition(results []football.TeamMatchResult, season football.SeasonSummary, runnerUpID uint) football.TeamEdition {
	e := football.TeamEdition{
		TeamRecord: tally(results),
		SeasonID:   season.SeasonID,
		Year:       uint(season.StartDate.Year()),
		Hosts:      season.Hosts,
	}

	var furthest uint

	for _, result := range results {
		if isThirdPlaceStage(result.StageName) {
			continue
		}

		if e.Stage == "" || result.StageOrder > furthest {
			e.Stage, furthest = result.StageName, result.StageOrder
		}
	}

	e.Champion = season.Champion != nil && season.Champion.TeamID == results[0].Team.TeamID
	e.RunnerUp = !e.Champion && (e.Stage == finalStageName || (runnerUpID != 0 && runnerUpID == results[0].Team.TeamID))

	return e
}

func tally(results []football.TeamMatchResult) football.TeamRecord {
	var record football.TeamRecord

	for _, result := range results {
		record.Played++
		record.GoalsFor += result.GoalsFor
		record.GoalsAgainst += result.GoalsAgainst

		switch {
		case result.GoalsFor > result.GoalsAgainst:
			record.Won++
			record.Points += pointsPerWin
		case result.GoalsFor < result.GoalsAgainst:
			record.Lost++
		default:
			record.Drawn++
			record.Points += pointsPerDraw
		}
	}

	return record
}

// isThirdPlaceStage tells FIFA's names for the third-place match, which is
// not a step towards the title.
func isThirdPlaceStage(name string) bool {
	switch name {
	case "Play-off for third place", "Match for third place", "Bronze final":
		return true
	default:
		return false
	}
}
