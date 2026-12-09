package fifa

import (
	"testing"
	"time"

	"fifa-dataset/pkg/football"
)

func TestClient_GetGroups(t *testing.T) {
	t.Parallel()

	c := newClientTestClient(t, "/competitiongroups?idSeason=285023", "groups.json")

	got, err := c.GetGroupsBySeasonID(t.Context(), 285023)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 10 {
		t.Fatalf("len = %d, want 10", len(got))
	}

	startDate, _ := time.Parse(time.RFC3339, "2026-06-11T00:00:00Z")
	endDate, _ := time.Parse(time.RFC3339, "2026-06-24T00:00:00Z")
	assertEqual(t, got[0], football.Group{
		GroupID:       289275,
		SeasonID:      285023,
		CompetitionID: 17,
		StageID:       289273,
		Name:          "Group A",
		StartDate:     startDate,
		EndDate:       endDate,
		Order:         1,
	})
}
