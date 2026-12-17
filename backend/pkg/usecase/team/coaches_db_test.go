package team

import (
	"testing"
	"time"

	"almanaque/internal/testdb"

	"almanaque/internal/database"
	"almanaque/pkg/football"
)

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestCoaches_SaveAndList(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	db := testdb.Open(t)
	seedSquadSeason(t, db)

	repository := database.NewPostgres(db)
	birth := time.Date(1961, time.March, 3, 0, 0, 0, 0, time.UTC)

	coaches := []football.Coach{
		{CoachID: 20, SeasonID: squadSeasonID, TeamID: squadHomeID, Name: "Zed ASSISTANT", Role: football.AssistantManager},
		{CoachID: 10, SeasonID: squadSeasonID, TeamID: squadHomeID, Name: "Ana MANAGER", BirthDate: birth, CountryCode: "BRA", Role: football.Manager},
		{CoachID: 11, SeasonID: squadSeasonID, TeamID: squadHomeID, Name: "Bob ASSISTANT", Role: football.AssistantManager},
		{CoachID: 30, SeasonID: squadSeasonID, TeamID: squadAwayID, Name: "Other MANAGER", Role: football.Manager},
		// the same coach listed twice in one run keeps the last one
		{CoachID: 30, SeasonID: squadSeasonID, TeamID: squadAwayID, Name: "Other MANAGER", Role: football.Manager, CountryCode: "ARG"},
	}

	if err := repository.SaveCoaches(t.Context(), coaches); err != nil {
		t.Fatal(err)
	}

	assertHomeCoaches(t, repository, birth)

	// saving again updates what is stored instead of failing or duplicating
	coaches[1].Name = "Ana CORRECTED"
	if err := repository.SaveCoaches(t.Context(), coaches); err != nil {
		t.Fatal(err)
	}

	got, err := repository.ListCoachesByTeamAndSeasonID(t.Context(), squadHomeID, squadSeasonID)
	if err != nil || len(got) != 3 || got[0].Name != "Ana CORRECTED" {
		t.Fatalf("after the second save: %+v, %v", got, err)
	}

	away, err := repository.ListCoachesByTeamAndSeasonID(t.Context(), squadAwayID, squadSeasonID)
	if err != nil || len(away) != 1 || away[0].CountryCode != "ARG" {
		t.Fatalf("away = %+v, %v, want the last of the duplicates", away, err)
	}

	// a team with none is an empty list, not an error
	none, err := repository.ListCoachesByTeamAndSeasonID(t.Context(), 999, squadSeasonID)
	if err != nil || len(none) != 0 {
		t.Fatalf("none = %+v, %v", none, err)
	}
}

// assertHomeCoaches checks the manager comes first and the assistants follow by
// name, with the optional fields stored as given.
func assertHomeCoaches(t *testing.T, repository *database.Postgres, birth time.Time) {
	t.Helper()

	got, err := repository.ListCoachesByTeamAndSeasonID(t.Context(), squadHomeID, squadSeasonID)
	if err != nil {
		t.Fatal(err)
	}

	wantIDs := []uint{10, 11, 20}
	if len(got) != len(wantIDs) {
		t.Fatalf("got %d coaches, want %d", len(got), len(wantIDs))
	}

	for i, id := range wantIDs {
		if got[i].CoachID != id {
			t.Fatalf("coach %d = %d, want %d", i, got[i].CoachID, id)
		}
	}

	if got[0].Role != football.Manager || !got[0].BirthDate.Equal(birth) || got[0].CountryCode != "BRA" || !got[1].BirthDate.IsZero() {
		t.Fatalf("manager = %+v, assistant birth = %v", got[0], got[1].BirthDate)
	}
}
