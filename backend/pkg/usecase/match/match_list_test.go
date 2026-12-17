package match

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"almanaque/internal/testdb"

	"almanaque/internal/database"
	"almanaque/pkg/apperr"
	"almanaque/pkg/football"
)

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestListMatches_Execute(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	const (
		seasonID uint = 255711
		groupID  uint = 285065
		groupStg uint = 285063
		finalStg uint = 285077
	)

	db := testdb.Open(t)
	repository := database.NewPostgres(db)
	uc := NewListMatches(repository)
	ctx := context.Background()

	testdb.SeedWorldCup(t, repository)
	testdb.Exec(t, db, `INSERT INTO stage (stage_id, season_id, competition_id, name, start_date, end_date, type, "order", created_at, updated_at) VALUES
		($1, $3, 17, 'First Stage', '2022-11-20', '2022-12-02', 'GroupStage', 1, now(), now()),
		($2, $3, 17, 'Final', '2022-12-18', '2022-12-18', 'Knockout', 6, now(), now())`, groupStg, finalStg, seasonID)
	testdb.Exec(t, db, `INSERT INTO "group" (group_id, season_id, competition_id, stage_id, name, start_date, end_date, "order", created_at, updated_at)
		VALUES ($1, $2, 17, $3, 'Group C', '2022-11-20', '2022-12-02', 3, now(), now())`, groupID, seasonID, groupStg)
	testdb.Exec(t, db, `INSERT INTO city (city_id, name, country_code, created_at, updated_at) VALUES (7, 'Lusail', 'QAT', now(), now())`)
	testdb.Exec(t, db, `INSERT INTO stadium (stadium_id, name, city_id, created_at, updated_at) VALUES (0, 'Test Stadium', 7, now(), now())`)

	// Saved out of kickoff order, and in the group stage, a match without
	// Argentina, and a knockout match.
	saveListedMatch(t, repository, 3, finalStg, nil, 1, 4, time.Date(2022, 12, 18, 15, 0, 0, 0, time.UTC))
	saveListedMatch(t, repository, 2, groupStg, new(groupID), 4, 2, time.Date(2022, 11, 21, 15, 0, 0, 0, time.UTC))
	saveListedMatch(t, repository, 1, groupStg, new(groupID), 1, 2, time.Date(2022, 11, 20, 15, 0, 0, 0, time.UTC))

	assertListedIDs(t, uc, football.MatchFilter{SeasonID: seasonID}, 1, 2, 3)
	assertListedIDs(t, uc, football.MatchFilter{SeasonID: seasonID, StageID: new(finalStg)}, 3)
	assertListedIDs(t, uc, football.MatchFilter{SeasonID: seasonID, GroupID: new(groupID)}, 1, 2)
	assertListedIDs(t, uc, football.MatchFilter{SeasonID: seasonID, TeamID: new(uint(1))}, 1, 3)
	assertListedIDs(t, uc, football.MatchFilter{SeasonID: seasonID, TeamID: new(uint(2))}, 1, 2)
	assertListedIDs(t, uc, football.MatchFilter{SeasonID: seasonID, StageID: new(groupStg), TeamID: new(uint(1))}, 1)

	empty, err := uc.Execute(ctx, football.MatchFilter{SeasonID: seasonID, TeamID: new(uint(99))})
	if err != nil || empty == nil || len(empty) != 0 {
		t.Errorf("no match for the filter = %v, %v, want an empty non-nil slice", empty, err)
	}

	got, err := uc.Execute(ctx, football.MatchFilter{SeasonID: seasonID})
	if err != nil {
		t.Fatal(err)
	}

	first, last := got[0], got[2]
	if first.Home.Name != "Argentina" || first.Away.Name != "France" || first.Stage.Name != "First Stage" ||
		first.Group == nil || first.Group.Name != "Group C" || first.Stadium.Name != "Test Stadium" {
		t.Errorf("first entry = %+v, want Argentina v France in Group C at Test Stadium", first)
	}

	if last.Group != nil || last.Stage.Name != "Final" {
		t.Errorf("last entry = %+v, want the Final without a group", last)
	}

	if _, err := uc.Execute(ctx, football.MatchFilter{SeasonID: 1}); !errors.Is(err, apperr.ErrRecordNotFound) {
		t.Errorf("unknown season error = %v, want ErrRecordNotFound", err)
	}
}

func saveListedMatch(t *testing.T, repository *database.Postgres, matchID, stageID uint, groupID *uint, home, away uint, kickoff time.Time) {
	t.Helper()

	match := football.Match{
		MatchKey:    football.MatchKey{MatchID: matchID, CompetitionID: 17, SeasonID: 255711, StageID: stageID, GroupID: groupID},
		Date:        kickoff,
		LocalDate:   kickoff,
		HomeTeam:    football.MatchTeam{TeamID: home},
		AwayTeam:    football.MatchTeam{TeamID: away},
		MatchNumber: matchID,
	}
	if err := repository.SaveMatch(context.Background(), match); err != nil {
		t.Fatal(err)
	}
}

func assertListedIDs(t *testing.T, uc *ListMatches, filter football.MatchFilter, want ...uint) {
	t.Helper()

	got, err := uc.Execute(context.Background(), filter)
	if err != nil {
		t.Fatal(err)
	}

	ids := make([]uint, len(got))
	for i, entry := range got {
		ids[i] = entry.MatchID
	}

	if !slices.Equal(ids, want) {
		t.Fatalf("matches for %+v = %v, want %v", filter, ids, want)
	}
}
