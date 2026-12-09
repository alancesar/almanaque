package fifa

import (
	"testing"
	"time"

	"fifa-dataset/pkg/football"
)

func TestClient_GetSquads(t *testing.T) {
	t.Parallel()

	c := newClientTestClient(t, "/teams/squads/all/17/285023", "squads.json")

	got, err := c.GetSquads(t.Context(), 17, 285023)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 3 {
		t.Fatalf("len = %d, want 3", len(got))
	}

	if len(got[0].Players) != 10 {
		t.Fatalf("squad 0 players len = %d, want 10", len(got[0].Players))
	}

	birthDate, _ := time.Parse(time.RFC3339, "1994-06-24T00:00:00Z")
	assertEqual(t, got[0].Players[0], football.SquadPlayer{
		Player: football.Player{
			PlayerID:  448217,
			Name:      "Matt TURNER",
			ShortName: "TURNER",
			BirthDate: birthDate,
			Height:    190,
			Weight:    79,
		},
		TeamID:    43921,
		SeasonID:  285023,
		JerseyNum: new(uint(1)),
		Position:  football.Goalkeeper,
	})
}
