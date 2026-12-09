package fifa

import (
	"testing"
	"time"

	"fifa-dataset/pkg/football"
)

func TestClient_GetStages(t *testing.T) {
	t.Parallel()

	c := newClientTestClient(t, "/stages?idSeason=285023", "stages.json")

	got, err := c.GetStagesBySeasonID(t.Context(), 285023)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) == 0 {
		t.Fatalf("len = 0, want > 0")
	}

	startDate, _ := time.Parse(time.RFC3339, "2026-07-19T19:00:00Z")
	endDate, _ := time.Parse(time.RFC3339, "2026-07-19T19:00:00Z")
	assertEqual(t, got[0], football.Stage{
		StageID:       289292,
		SeasonID:      285023,
		CompetitionID: 17,
		Name:          "Final",
		StartDate:     startDate,
		EndDate:       endDate,
		Type:          football.Knockout,
		Order:         7,
	})
}
