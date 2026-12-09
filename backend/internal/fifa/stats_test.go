package fifa

import (
	"testing"
	"time"

	"fifa-dataset/pkg/football"
)

func TestClient_GetStatsByCompetitionID(t *testing.T) {
	t.Parallel()

	c := newClientTestClient(t, "/competitionstatistics/competition/17", "stats.json")

	got, err := c.GetStatsByCompetitionID(t.Context(), 17)
	if err != nil {
		t.Fatal(err)
	}

	if got.CompetitionID != 17 {
		t.Errorf("CompetitionID = %d, want 17", got.CompetitionID)
	}

	if len(got.SeasonStats) != 10 {
		t.Fatalf("len(SeasonStats) = %d, want 10", len(got.SeasonStats))
	}

	assertEqual(t, got.SeasonStats[0], football.SeasonStats{
		SeasonID:            1,
		Name:                "1930 FIFA World Cup Uruguay™",
		AvgAttendance:       0,
		AvgTotalAttempts:    0.0,
		GoalsPerMatch:       3.8888888888888888,
		GoalsScored:         70,
		MatchesPlayed:       18,
		QualifiedTeams:      11,
		RedCardsPerMatch:    0.055555555555555552,
		YellowCardsPerMatch: 0.0,
		StartDate:           time.Date(1930, 7, 13, 18, 0, 0, 0, time.UTC),
		EndDate:             time.Date(1930, 7, 30, 0, 0, 0, 0, time.UTC),
	})
}
