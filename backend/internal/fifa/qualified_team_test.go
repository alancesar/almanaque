package fifa

import (
	"testing"
)

func TestClient_GetQualifiedTeams(t *testing.T) {
	t.Parallel()

	c := newClientTestClient(t, "/teamsqualified/season/289120?count=500", "qualified_teams_289120.json")

	got, err := c.GetQualifiedTeams(t.Context(), 289120)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 3 {
		t.Fatalf("len(qualified) = %d, want 3", len(got))
	}

	first := got[0]
	assertEqual(t, first.SeasonID, uint(289120))
	assertEqual(t, first.CompetitionID, uint(103))
	assertEqual(t, first.TeamID, uint(1882881))
	assertEqual(t, first.CountryCode, "BRA")
}
