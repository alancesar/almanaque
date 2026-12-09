package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"fifa-dataset/internal/database"
	"fifa-dataset/pkg/football"
)

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestSeasonReadModels_RoundTrip(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	const (
		seasonID uint = 255711
		groupID  uint = 285065
		groupStg uint = 285063
		finalStg uint = 285077
		koStg    uint = 285073
	)

	db := newBackfillDB(t)
	repository := database.NewPostgres(db)
	ctx := context.Background()

	seedWorldCup(t, repository)
	mustExec(t, db, `INSERT INTO stage (stage_id, season_id, competition_id, name, start_date, end_date, type, "order", created_at, updated_at) VALUES
		($1, $4, 17, 'First Stage', '2022-11-20', '2022-12-02', 'GroupStage', 1, now(), now()),
		($2, $4, 17, 'Round of 16', '2022-12-03', '2022-12-06', 'Knockout', 2, now(), now()),
		($3, $4, 17, 'Final', '2022-12-18', '2022-12-18', 'Knockout', 6, now(), now())`, groupStg, koStg, finalStg, seasonID)
	mustExec(t, db, `INSERT INTO "group" (group_id, season_id, competition_id, stage_id, name, start_date, end_date, "order", created_at, updated_at)
		VALUES ($1, $2, 17, $3, 'Group C', '2022-11-20', '2022-12-02', 3, now(), now())`, groupID, seasonID, groupStg)
	mustExec(t, db, `INSERT INTO player (player_id, name, short_name, birth_date, weight, height, created_at, updated_at)
		VALUES (10, 'Lionel MESSI', 'MESSI', '1987-06-24', 0, 0, now(), now()), (11, 'Kylian MBAPPE', 'MBAPPE', '1998-12-20', 0, 0, now(), now())`)
	mustExec(t, db, `INSERT INTO stadium (stadium_id, name, city_id, created_at, updated_at) VALUES (0, 'Test Stadium', NULL, now(), now())`)

	saveReadModelMatch(t, repository, 1, koStg, 20000, 1)
	saveReadModelMatch(t, repository, 3, finalStg, 80000, 2)
	saveReadModelMatch(t, repository, 2, koStg, 40000, 3)

	if err := repository.SaveStandings(ctx, []football.Standing{
		{SeasonID: seasonID, CompetitionID: 17, StageID: groupStg, GroupID: new(groupID), TeamID: 2, Position: 2, Points: 4},
		{SeasonID: seasonID, CompetitionID: 17, StageID: groupStg, GroupID: new(groupID), TeamID: 1, Position: 1, Points: 6, GoalDifference: -1, QualificationStatus: "ConfirmedQualified"},
	}); err != nil {
		t.Fatal(err)
	}

	scorers := []football.TopScorer{
		{PlayerRanking: football.PlayerRanking{SeasonID: seasonID, PlayerID: 10, TeamID: 1, Rank: 2}, Goals: 7, Assists: 3},
		{PlayerRanking: football.PlayerRanking{SeasonID: seasonID, PlayerID: 11, TeamID: 2, Rank: 1}, Goals: 8, Assists: 2},
	}
	if err := repository.SaveTopScorers(ctx, scorers); err != nil {
		t.Fatal(err)
	}

	// Saved again with a changed rank: rows already stored are updated.
	scorers[0].Rank = 3
	if err := repository.SaveTopScorers(ctx, scorers[:1]); err != nil {
		t.Fatal(err)
	}

	stats := football.SeasonStats{SeasonID: seasonID, GoalsScored: 172, MatchesPlayed: 64, AvgAttendance: 53191, GoalsPerMatch: 2.69, StartDate: time.Date(2022, 11, 20, 0, 0, 0, 0, time.UTC)}
	if err := repository.SaveSeasonStats(ctx, stats); err != nil {
		t.Fatal(err)
	}

	if err := repository.SaveTopAttempts(ctx, []football.TopAttempt{
		{PlayerRanking: football.PlayerRanking{SeasonID: seasonID, PlayerID: 10, TeamID: 1, Rank: 1, MatchesPlayed: 7, MinutesPlayed: 690}, Attempts: 32, AttemptsOnTarget: 19, AttemptsOffTarget: 10, AttemptsBlocked: 3},
		{PlayerRanking: football.PlayerRanking{SeasonID: seasonID, PlayerID: 11, TeamID: 2, Rank: 2, MatchesPlayed: 7, MinutesPlayed: 597}, Attempts: 31, AttemptsOnTarget: 13},
	}); err != nil {
		t.Fatal(err)
	}

	// Includes a non-player ID (999999, e.g. a booked coach) that must be
	// skipped without failing the player FK.
	if err := repository.SaveTopCards(ctx, []football.TopCard{
		{PlayerRanking: football.PlayerRanking{SeasonID: seasonID, PlayerID: 10, TeamID: 1, Rank: 1, MatchesPlayed: 7, MinutesPlayed: 690}, YellowCards: 1, RedCards: 0, FoulsCommitted: 10},
		{PlayerRanking: football.PlayerRanking{SeasonID: seasonID, PlayerID: 999999, TeamID: 2, Rank: 2, MatchesPlayed: 1}, YellowCards: 1},
	}); err != nil {
		t.Fatal(err)
	}

	if err := repository.SaveTopSavers(ctx, []football.TopSaver{
		{PlayerRanking: football.PlayerRanking{SeasonID: seasonID, PlayerID: 10, TeamID: 1, Rank: 1, MatchesPlayed: 7, MinutesPlayed: 690}, Saves: 25, SavesRate: 83.3},
	}); err != nil {
		t.Fatal(err)
	}

	assertReadModelStandings(t, NewGetGroupStandings(repository), seasonID)
	assertReadModelScorers(t, NewListTopScorers(repository), seasonID)
	assertReadModelAssistsFallback(t, NewListTopAssists(repository), seasonID)
	assertReadModelAssistsTimeline(t, repository, NewListTopAssists(repository), seasonID, finalStg)
	assertReadModelAttempts(t, NewListTopAttempts(repository), seasonID)
	assertReadModelCards(t, NewListTopCards(repository), seasonID)
	assertReadModelSavers(t, NewListTopSavers(repository), seasonID)
	assertReadModelBracket(t, NewGetKnockoutBracket(repository), seasonID)
	assertReadModelOverview(t, NewGetSeasonOverview(repository), seasonID)
}

func saveReadModelMatch(t *testing.T, repository *database.Postgres, matchID, stageID, attendance, number uint) {
	t.Helper()

	match := football.Match{
		MatchKey:     football.MatchKey{MatchID: matchID, CompetitionID: 17, SeasonID: 255711, StageID: stageID},
		Attendance:   attendance,
		HomeTeam:     football.MatchTeam{TeamID: 1},
		AwayTeam:     football.MatchTeam{TeamID: 2},
		MatchNumber:  number,
		RegularScore: football.Score{Home: 1, Away: 1},
	}
	if err := repository.SaveMatch(context.Background(), match); err != nil {
		t.Fatal(err)
	}
}

func assertReadModelStandings(t *testing.T, uc *GetGroupStandings, seasonID uint) {
	t.Helper()

	got, err := uc.Execute(context.Background(), seasonID)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 || got[0].Group.Name != "Group C" || len(got[0].Entries) != 2 {
		t.Fatalf("group standings = %+v, want one Group C with 2 entries", got)
	}

	first := got[0].Entries[0]
	if first.TeamID != 1 || first.Team.Name != "Argentina" || first.Position != 1 || first.GoalDifference != -1 || first.QualificationStatus != "ConfirmedQualified" {
		t.Errorf("first entry = %+v, want Argentina in position 1 with goal difference -1", first)
	}

	if got[0].Entries[1].TeamID != 2 {
		t.Errorf("second entry team = %d, want 2", got[0].Entries[1].TeamID)
	}

	empty, err := uc.Execute(context.Background(), 999)
	if err != nil || empty == nil || len(empty) != 0 {
		t.Errorf("unknown season standings = %+v, %v, want an empty slice", empty, err)
	}
}

func assertReadModelScorers(t *testing.T, uc *ListTopScorers, seasonID uint) {
	t.Helper()

	got, err := uc.Execute(context.Background(), seasonID)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 2 || got[0].PlayerID != 11 || got[0].Player.Name != "Kylian MBAPPE" || got[0].Team.Name != "France" || got[0].Goals != 8 {
		t.Fatalf("top scorers = %+v, want Mbappé (France, 8 goals) first", got)
	}

	if got[1].PlayerID != 10 || got[1].Rank != 3 {
		t.Errorf("second scorer = %+v, want Messi with the updated rank 3", got[1])
	}
}

func assertReadModelBracket(t *testing.T, uc *GetKnockoutBracket, seasonID uint) {
	t.Helper()

	got, err := uc.Execute(context.Background(), seasonID)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 2 || got[0].Stage.Name != "Round of 16" || got[1].Stage.Name != "Final" {
		t.Fatalf("bracket = %+v, want Round of 16 then Final, without the group stage", got)
	}

	if len(got[0].Matches) != 2 || got[0].Matches[0].MatchID != 1 || got[0].Matches[1].MatchID != 2 || len(got[1].Matches) != 1 {
		t.Errorf("bracket matches = %+v, want matches 1, 2 then the final, by match number", got)
	}
}

func assertReadModelOverview(t *testing.T, uc *GetSeasonOverview, seasonID uint) {
	t.Helper()

	got, err := uc.Execute(context.Background(), seasonID)
	if err != nil {
		t.Fatal(err)
	}

	if got.Stats == nil || got.Stats.GoalsScored != 172 || got.Stats.MatchesPlayed != 64 || got.Stats.AvgAttendance != 53191 {
		t.Errorf("overview stats = %+v, want FIFA's 172 goals in 64 matches", got.Stats)
	}

	if got.TotalAttendance != 140000 {
		t.Errorf("TotalAttendance = %d, want 140000", got.TotalAttendance)
	}

	if len(got.Stages) != 3 || got.Stages[0].Name != "First Stage" || got.Stages[2].Name != "Final" {
		t.Errorf("stages = %+v, want 3 in playing order", got.Stages)
	}

	if _, err := uc.Execute(context.Background(), 999); !errors.Is(err, football.ErrRecordNotFound) {
		t.Errorf("unknown season err = %v, want ErrRecordNotFound", err)
	}
}

func assertReadModelAssistsFallback(t *testing.T, uc *ListTopAssists, seasonID uint) {
	t.Helper()

	got, err := uc.Execute(context.Background(), seasonID)
	if err != nil {
		t.Fatal(err)
	}

	// Without match_assist rows, ListTopAssists falls back to season_top_scorer.
	if len(got) != 2 || got[0].PlayerID != 10 || got[0].Assists != 3 || got[1].PlayerID != 11 || got[1].Assists != 2 {
		t.Fatalf("fallback top assists = %+v, want Messi (3) then Mbappé (2)", got)
	}
}

func assertReadModelAssistsTimeline(
	t *testing.T,
	repository *database.Postgres,
	uc *ListTopAssists,
	seasonID, stageID uint,
) {
	t.Helper()

	timeline := football.MatchTimeline{
		MatchKey: football.MatchKey{MatchID: 3, CompetitionID: 17, SeasonID: seasonID, StageID: stageID},
		Assists: []football.MatchAssist{
			{EventID: 1, TeamID: 2, ScorerID: 10, AssistPlayerID: 11, Minute: "36'", Period: football.FirstHalf},
			{EventID: 2, TeamID: 2, ScorerID: 10, AssistPlayerID: 11, Minute: "81'", Period: football.SecondHalf},
		},
	}
	if err := repository.SaveMatchTimeline(context.Background(), timeline); err != nil {
		t.Fatal(err)
	}

	got, err := uc.Execute(context.Background(), seasonID)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 || got[0].PlayerID != 11 || got[0].Assists != 2 || got[0].Rank != 1 || got[0].Team.Name != "France" {
		t.Fatalf("timeline top assists = %+v, want Mbappé (France, 2 assists, rank 1)", got)
	}
}

func assertReadModelAttempts(t *testing.T, uc *ListTopAttempts, seasonID uint) {
	t.Helper()

	got, err := uc.Execute(context.Background(), seasonID)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 2 || got[0].PlayerID != 10 || got[0].Attempts != 32 || got[0].AttemptsOnTarget != 19 {
		t.Fatalf("top attempts = %+v, want Messi (32 attempts, 19 on target) first", got)
	}
}

func assertReadModelCards(t *testing.T, uc *ListTopCards, seasonID uint) {
	t.Helper()

	got, err := uc.Execute(context.Background(), seasonID)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 || got[0].PlayerID != 10 || got[0].YellowCards != 1 || got[0].FoulsCommitted != 10 {
		t.Fatalf("top cards = %+v, want only Messi (unknown player skipped)", got)
	}
}

func assertReadModelSavers(t *testing.T, uc *ListTopSavers, seasonID uint) {
	t.Helper()

	got, err := uc.Execute(context.Background(), seasonID)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 || got[0].PlayerID != 10 || got[0].Saves != 25 || got[0].SavesRate != 83.3 {
		t.Fatalf("top savers = %+v, want 25 saves at 83.3%%", got)
	}
}
