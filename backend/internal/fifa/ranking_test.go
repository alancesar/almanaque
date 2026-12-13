package fifa

import (
	"testing"
	"time"

	"fifa-dataset/pkg/football"
)

func TestClient_GetApprovedRankings(t *testing.T) {
	t.Parallel()

	c := newClientTestClient(t, "/fifarankings/rankings/approved?gender=2&sportType=0&count=400", "ranking_approved.json")

	got, err := c.GetApprovedRankings(t.Context(), football.Female)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 3 {
		t.Fatalf("got %d teams, want 3", len(got))
	}

	assertEqual(t, got[0], football.TeamRanking{
		TeamID:       1884823,
		CountryCode:  "ESP",
		Gender:       football.Female,
		Rank:         1,
		Points:       2120.527,
		RatedMatches: 315,
	})
}

func TestClient_GetRankingPublication(t *testing.T) {
	t.Parallel()

	c := newClientTestClient(t, "/rankingschedules/all?gender=2&type=0&count=5", "ranking_schedules.json")

	got, err := c.GetRankingPublication(t.Context(), football.Female)
	if err != nil {
		t.Fatal(err)
	}

	if want := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC); !got.Equal(want) {
		t.Errorf("publication = %v, want %v", got, want)
	}
}
