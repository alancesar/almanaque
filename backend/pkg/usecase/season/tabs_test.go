package season_test

import (
	"context"
	"errors"
	"testing"

	"almanaque/internal/database"
	"almanaque/internal/testdb"
	"almanaque/pkg/apperr"
	"almanaque/pkg/football"
	"almanaque/pkg/usecase/season"
	"almanaque/pkg/usecase/stadium"
)

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestSeasonTabs_RoundTrip(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	const (
		seasonID uint = 255711
		groupID  uint = 285065
		groupStg uint = 285063
	)

	db := testdb.Open(t)
	repository := database.NewPostgres(db)
	ctx := context.Background()

	testdb.SeedWorldCup(t, repository)
	testdb.Exec(t, db, `INSERT INTO stage (stage_id, season_id, competition_id, name, start_date, end_date, type, "order", created_at, updated_at)
		VALUES ($1, $2, 17, 'First Stage', '2022-11-20', '2022-12-02', 'GroupStage', 1, now(), now())`, groupStg, seasonID)
	testdb.Exec(t, db, `INSERT INTO "group" (group_id, season_id, competition_id, stage_id, name, start_date, end_date, "order", created_at, updated_at)
		VALUES ($1, $2, 17, $3, 'Group C', '2022-11-20', '2022-12-02', 3, now(), now())`, groupID, seasonID, groupStg)
	testdb.Exec(t, db, `INSERT INTO city (city_id, name, country_code, created_at, updated_at) VALUES (9, 'LUSAIL', 'QAT', now(), now())`)
	testdb.Exec(t, db, `INSERT INTO stadium (stadium_id, name, city_id, created_at, updated_at)
		VALUES (0, 'Test Stadium', NULL, now(), now()),
			(5, 'Unknown Venue', 9, now(), now()),
			(400090323, 'Lusail Stadium', 9, now(), now())`)

	testdb.SaveReadModelMatch(t, repository, 1, groupStg, 80000, 1)
	testdb.SaveReadModelMatch(t, repository, 2, groupStg, 70001, 2)
	testdb.SaveReadModelMatch(t, repository, 3, groupStg, 10000, 3)
	testdb.SaveReadModelMatch(t, repository, 4, groupStg, 5000, 4)
	testdb.Exec(t, db, `INSERT INTO stadium_metadata (stadium_id, capacity, opened_year, latitude, longitude, photo_url)
		VALUES (400090323, 88966, 2022, 25.42, 51.49, 'https://upload.wikimedia.org/a.jpg')`)
	testdb.Exec(t, db, `INSERT INTO stadium_photo (stadium_id, status, photo_updated_at) VALUES (400090323, 'stored', now())`)
	testdb.Exec(t, db, `UPDATE match SET stadium_id = 400090323 WHERE match_id IN (1, 2)`)
	testdb.Exec(t, db, `UPDATE match SET stadium_id = 5 WHERE match_id = 4`)

	if err := repository.SaveStandings(ctx, []football.Standing{
		{SeasonID: seasonID, CompetitionID: 17, StageID: groupStg, GroupID: new(groupID), TeamID: 2, Position: 2, Points: 4},
		{SeasonID: seasonID, CompetitionID: 17, StageID: groupStg, GroupID: new(groupID), TeamID: 1, Position: 1, Points: 6},
	}); err != nil {
		t.Fatal(err)
	}

	assertSeasonTeams(t, season.NewListTeams(repository), seasonID)
	assertSeasonStadiums(t, stadium.NewListStadiums(repository), seasonID)
	assertStadiumDetails(t, stadium.NewGetStadium(repository), seasonID)
}

func assertSeasonTeams(t *testing.T, uc *season.ListTeams, seasonID uint) {
	t.Helper()

	got, err := uc.Execute(context.Background(), seasonID)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 2 || got[0].TeamID != 1 || got[0].Position != 1 || got[0].Points != 6 || got[0].GroupID == nil || got[1].TeamID != 2 {
		t.Fatalf("teams = %+v, want Argentina (1st, 6 pts) then France", got)
	}

	empty, err := uc.Execute(context.Background(), 999)
	if err != nil || empty == nil || len(empty) != 0 {
		t.Errorf("unknown season teams = %+v, %v, want an empty slice", empty, err)
	}
}

func assertSeasonStadiums(t *testing.T, uc *stadium.ListStadiums, seasonID uint) {
	t.Helper()

	got, err := uc.Execute(context.Background(), seasonID)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 2 {
		t.Fatalf("stadiums = %+v, want Lusail and Unknown Venue (matches without a stadium are left out)", got)
	}

	assertLusailStadium(t, got[0])
	assertUnknownStadium(t, got[1])

	empty, err := uc.Execute(context.Background(), 999)
	if err != nil || empty == nil || len(empty) != 0 {
		t.Errorf("unknown season stadiums = %+v, %v, want an empty slice", empty, err)
	}
}

func assertLusailStadium(t *testing.T, got football.StadiumSummary) {
	t.Helper()

	if got.Name != "Lusail Stadium" || got.CityName != "LUSAIL" || got.CountryCode != "QAT" {
		t.Errorf("lusail identity = %+v, want Lusail Stadium in LUSAIL, QAT", got)
	}

	if got.Matches != 2 || got.TotalAttendance != 150001 || got.AverageAttendance != 75001 {
		t.Errorf("lusail attendance = %+v, want 2 matches, 150001 total, 75001 average", got)
	}

	if got.Capacity != 88966 || got.OpenedYear != 2022 || got.Location == nil || got.PhotoURL == "" {
		t.Errorf("lusail metadata = %+v, want capacity 88966, opened 2022, location and photo", got)
	}
}

func assertUnknownStadium(t *testing.T, got football.StadiumSummary) {
	t.Helper()

	if got.Name != "Unknown Venue" || got.Capacity != 0 || got.OpenedYear != 0 || got.Location != nil || got.PhotoURL != "" {
		t.Errorf("unknown = %+v, want zero/nil metadata when stadium_metadata has no row", got)
	}
}

func assertStadiumDetails(t *testing.T, uc *stadium.GetStadium, seasonID uint) {
	t.Helper()

	got, err := uc.Execute(context.Background(), 400090323)
	if err != nil {
		t.Fatal(err)
	}

	assertLusailStadium(t, got.StadiumSummary)

	if len(got.Seasons) != 1 || got.Seasons[0].SeasonID != seasonID || got.Seasons[0].Matches != 2 || got.Seasons[0].TotalAttendance != 150001 {
		t.Errorf("lusail seasons = %+v, want one season with 2 matches and 150001 attendance", got.Seasons)
	}

	idle, err := uc.Execute(context.Background(), 5)
	if err != nil || idle.Matches != 1 || len(idle.Seasons) != 1 {
		t.Errorf("unknown venue = %+v, %v, want its single match and season", idle, err)
	}

	if _, err := uc.Execute(context.Background(), 999); !errors.Is(err, apperr.ErrRecordNotFound) {
		t.Errorf("unknown stadium error = %v, want ErrRecordNotFound", err)
	}
}
