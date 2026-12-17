package team

import (
	"context"
	"errors"
	"testing"
	"time"

	"almanaque/pkg/apperr"
	"almanaque/pkg/football"
)

type (
	fakeTeamHistoryReader struct {
		results []football.TeamMatchResult
		seasons []football.SeasonSummary
		runners map[uint]uint
	}
)

func (f fakeTeamHistoryReader) ListTeamMatchResults(context.Context, uint) ([]football.TeamMatchResult, error) {
	return f.results, nil
}

func (f fakeTeamHistoryReader) ListSeasons(context.Context, uint) ([]football.SeasonSummary, error) {
	return f.seasons, nil
}

func (f fakeTeamHistoryReader) ListSeasonRunnersUp(context.Context, uint) (map[uint]uint, error) {
	return f.runners, nil
}

func TestListTeamSummaries_Execute(t *testing.T) {
	t.Parallel()

	got, err := NewListTeamSummaries(teamHistoryFixture()).Execute(t.Context(), 17)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(got) != 2 || got[0].Name != "Argentina" || got[1].Name != "France" {
		t.Fatalf("summaries = %+v, want Argentina then France", got)
	}

	arg := got[0]
	want := football.TeamRecord{Played: 5, Won: 0, Drawn: 3, Lost: 2, GoalsFor: 8, GoalsAgainst: 10, Points: 3}

	if arg.TeamRecord != want {
		t.Errorf("record = %+v, want %+v", arg.TeamRecord, want)
	}

	if arg.Editions != 2 || arg.Titles != 1 || arg.LastTitleYear != 2022 {
		t.Errorf("editions/titles/year = %d/%d/%d, want 2/1/2022", arg.Editions, arg.Titles, arg.LastTitleYear)
	}
}

func TestListTeamSummaries_Execute_RequiresCompetition(t *testing.T) {
	t.Parallel()

	_, err := NewListTeamSummaries(teamHistoryFixture()).Execute(t.Context(), 0)
	if !errors.Is(err, apperr.ErrInvalidInput) {
		t.Errorf("err = %v, want ErrInvalidInput", err)
	}
}

func TestGetTeamHistory_Execute(t *testing.T) {
	t.Parallel()

	got, err := NewGetTeamHistory(teamHistoryFixture()).Execute(t.Context(), 1, 17)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(got.Seasons) != 2 || got.Seasons[0].SeasonID != 22 || got.Seasons[1].SeasonID != 18 {
		t.Fatalf("seasons = %+v, want 2022 then 2018", got.Seasons)
	}

	final := got.Seasons[0]
	if final.Stage != "Final" || !final.Champion || final.RunnerUp || final.Year != 2022 {
		t.Errorf("2022 = %+v, want a Final champion (third-place match ignored)", final)
	}

	if final.Drawn != 2 || final.Points != 2 {
		t.Errorf("2022 draws/points = %d/%d, want 2/2 (shootout counts as a draw)", final.Drawn, final.Points)
	}

	if last := got.Seasons[1]; last.Stage != "Round of 16" || last.Champion || last.RunnerUp {
		t.Errorf("2018 = %+v, want eliminated in the Round of 16", last)
	}
}

func TestGetTeamHistory_Execute_RunnerUp(t *testing.T) {
	t.Parallel()

	got, err := NewGetTeamHistory(teamHistoryFixture()).Execute(t.Context(), 2, 17)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(got.Seasons) != 1 || !got.Seasons[0].RunnerUp || got.Seasons[0].Champion {
		t.Errorf("seasons = %+v, want one runner-up edition", got.Seasons)
	}
}

func TestGetTeamHistory_Execute_RunnerUpWithoutFinal(t *testing.T) {
	t.Parallel()

	bra := football.Team{TeamID: 3, Name: "Brazil"}
	uru := football.Team{TeamID: 4, Name: "Uruguay"}
	swe := football.Team{TeamID: 5, Name: "Sweden"}
	reader := fakeTeamHistoryReader{
		seasons: []football.SeasonSummary{
			{Season: football.Season{SeasonID: 50, StartDate: time.Date(1950, time.June, 1, 0, 0, 0, 0, time.UTC)}, Champion: &uru},
		},
		results: []football.TeamMatchResult{
			{Team: bra, SeasonID: 50, StageName: "Final Round", StageOrder: 2, GoalsFor: 6, GoalsAgainst: 1},
			{Team: uru, SeasonID: 50, StageName: "Final Round", StageOrder: 2, GoalsFor: 1, GoalsAgainst: 0},
			{Team: swe, SeasonID: 50, StageName: "Final Round", StageOrder: 2, GoalsFor: 0, GoalsAgainst: 1},
		},
		runners: map[uint]uint{50: bra.TeamID},
	}

	for team, want := range map[uint]bool{bra.TeamID: true, uru.TeamID: false, swe.TeamID: false} {
		got, err := NewGetTeamHistory(reader).Execute(t.Context(), team, 17)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if got.Seasons[0].RunnerUp != want {
			t.Errorf("team %d runner-up = %v, want %v", team, got.Seasons[0].RunnerUp, want)
		}
	}
}

func TestGetTeamHistory_Execute_UnknownTeam(t *testing.T) {
	t.Parallel()

	_, err := NewGetTeamHistory(teamHistoryFixture()).Execute(t.Context(), 99, 17)
	if !errors.Is(err, apperr.ErrRecordNotFound) {
		t.Errorf("err = %v, want ErrRecordNotFound", err)
	}
}

func teamHistoryFixture() fakeTeamHistoryReader {
	arg := football.Team{TeamID: 1, Name: "Argentina"}
	fra := football.Team{TeamID: 2, Name: "France"}
	year := func(y int) time.Time { return time.Date(y, time.June, 1, 0, 0, 0, 0, time.UTC) }

	return fakeTeamHistoryReader{
		seasons: []football.SeasonSummary{
			{Season: football.Season{SeasonID: 22, StartDate: year(2022)}, Champion: &arg},
			{Season: football.Season{SeasonID: 18, StartDate: year(2018)}, Champion: &fra},
		},
		results: []football.TeamMatchResult{
			{Team: arg, SeasonID: 18, StageName: "First stage", StageOrder: 1, GoalsFor: 1, GoalsAgainst: 1},
			{Team: arg, SeasonID: 18, StageName: "Round of 16", StageOrder: 2, GoalsFor: 3, GoalsAgainst: 4},
			{Team: arg, SeasonID: 22, StageName: "First stage", StageOrder: 1, GoalsFor: 1, GoalsAgainst: 2},
			{Team: arg, SeasonID: 22, StageName: "Final", StageOrder: 5, GoalsFor: 3, GoalsAgainst: 3, ShootoutWon: true},
			{Team: arg, SeasonID: 22, StageName: "Play-off for third place", StageOrder: 6, GoalsFor: 0, GoalsAgainst: 0},
			{Team: fra, SeasonID: 22, StageName: "Final", StageOrder: 5, GoalsFor: 3, GoalsAgainst: 3},
		},
	}
}
