package team

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"almanaque/pkg/apperr"
	"almanaque/pkg/football"
)

const (
	pointsPerWin  = 3
	pointsPerDraw = 1

	finalStageName = "Final"
)

type (
	// HistoryReader reads the played matches and seasons of a competition.
	HistoryReader interface {
		ListTeamMatchResults(ctx context.Context, competitionID uint) ([]football.TeamMatchResult, error)
		ListSeasons(ctx context.Context, competitionID uint) ([]football.SeasonSummary, error)
		// ListSeasonRunnersUp maps a season ID to its runner-up for the
		// editions decided by a final league round instead of a final match;
		// any other edition is absent.
		ListSeasonRunnersUp(ctx context.Context, competitionID uint) (map[uint]uint, error)
		ListTeamHeirs(ctx context.Context) (football.TeamHeirs, error)
	}

	// ListTeamSummaries reads every team's record across a competition.
	ListTeamSummaries struct {
		r HistoryReader
	}

	// GetTeamHistory reads one team's record, edition by edition.
	GetTeamHistory struct {
		r HistoryReader
	}
)

// NewListTeamSummaries wires a ListTeamSummaries from its repository.
func NewListTeamSummaries(r HistoryReader) *ListTeamSummaries {
	return &ListTeamSummaries{
		r: r,
	}
}

// NewGetTeamHistory wires a GetTeamHistory from its repository.
func NewGetTeamHistory(r HistoryReader) *GetTeamHistory {
	return &GetTeamHistory{
		r: r,
	}
}

// Execute returns the record of every team that played the competition, by
// team name. A team that no longer exists counts for its heir and is left out,
// unless the heir never played the competition.
func (uc ListTeamSummaries) Execute(ctx context.Context, competitionID uint) ([]football.TeamSummary, error) {
	if competitionID == 0 {
		return nil, fmt.Errorf("%w: competition_id is required", apperr.ErrInvalidInput)
	}

	results, err := uc.r.ListTeamMatchResults(ctx, competitionID)
	if err != nil {
		return nil, err
	}

	seasons, err := uc.r.ListSeasons(ctx, competitionID)
	if err != nil {
		return nil, err
	}

	heirs, err := uc.r.ListTeamHeirs(ctx)
	if err != nil {
		return nil, err
	}

	teams, groups := groupResultsByTeam(results, heirs)
	summaries := make([]football.TeamSummary, 0, len(groups))

	for teamID, group := range groups {
		summaries = append(summaries, summarize(teams[teamID], group, seasons, heirs))
	}

	slices.SortFunc(summaries, func(a, b football.TeamSummary) int {
		return strings.Compare(a.Name, b.Name)
	})

	return summaries, nil
}

// Execute returns the team's record in the competition with one entry per
// edition it played, newest first, those of the teams it inherited included, or
// an error wrapping
// apperr.ErrRecordNotFound when it never played it.
func (uc GetTeamHistory) Execute(ctx context.Context, teamID, competitionID uint) (football.TeamHistory, error) {
	if competitionID == 0 {
		return football.TeamHistory{}, fmt.Errorf("%w: competition_id is required", apperr.ErrInvalidInput)
	}

	results, err := uc.r.ListTeamMatchResults(ctx, competitionID)
	if err != nil {
		return football.TeamHistory{}, err
	}

	heirs, err := uc.r.ListTeamHeirs(ctx)
	if err != nil {
		return football.TeamHistory{}, err
	}

	var (
		team     football.Team
		group    []football.TeamMatchResult
		bySeason = make(map[uint][]football.TeamMatchResult)
	)

	for _, result := range results {
		if result.Team.TeamID == teamID {
			team = result.Team
		}

		if heirs.Represents(result.Team.TeamID, teamID) {
			group = append(group, result)
			bySeason[result.SeasonID] = append(bySeason[result.SeasonID], result)
		}
	}

	if team.TeamID == 0 {
		return football.TeamHistory{}, fmt.Errorf("%w: team_id %d in competition_id %d", apperr.ErrRecordNotFound, teamID, competitionID)
	}

	seasons, err := uc.r.ListSeasons(ctx, competitionID)
	if err != nil {
		return football.TeamHistory{}, err
	}

	runnersUp, err := uc.r.ListSeasonRunnersUp(ctx, competitionID)
	if err != nil {
		return football.TeamHistory{}, err
	}

	history := football.TeamHistory{TeamSummary: summarize(team, group, seasons, heirs), Seasons: []football.TeamEdition{}}

	// seasons come newest first.
	for _, season := range seasons {
		if matches, ok := bySeason[season.SeasonID]; ok {
			history.Seasons = append(history.Seasons, edition(matches, season, runnersUp[season.SeasonID]))
		}
	}

	return history, nil
}

// groupResultsByTeam returns the teams that played and the results that count
// for each: a team's results go to its heir when the heir is among them.
func groupResultsByTeam(results []football.TeamMatchResult, heirs football.TeamHeirs) (map[uint]football.Team, map[uint][]football.TeamMatchResult) {
	teams := make(map[uint]football.Team)
	for _, result := range results {
		teams[result.Team.TeamID] = result.Team
	}

	groups := make(map[uint][]football.TeamMatchResult)

	for _, result := range results {
		teamID := result.Team.TeamID
		if _, played := teams[heirs[teamID]]; played {
			teamID = heirs[teamID]
		}

		groups[teamID] = append(groups[teamID], result)
	}

	return teams, groups
}

func summarize(team football.Team, results []football.TeamMatchResult, seasons []football.SeasonSummary, heirs football.TeamHeirs) football.TeamSummary {
	summary := football.TeamSummary{Team: team, TeamRecord: tally(results)}

	played := make(map[uint]bool)
	for _, result := range results {
		played[result.SeasonID] = true
	}

	summary.Editions = uint(len(played))

	for _, season := range seasons {
		if !played[season.SeasonID] || season.Champion == nil || !heirs.Represents(season.Champion.TeamID, team.TeamID) {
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
		Team:       results[0].Team,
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
