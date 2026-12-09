package fifa

import (
	"testing"

	"fifa-dataset/pkg/football"
)

func TestClient_GetStadiums(t *testing.T) {
	t.Parallel()

	c := newClientTestClient(t, "/stadiums/season/285023", "stadiums.json")

	got, err := c.GetStadiumsBySeasonID(t.Context(), 285023)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 10 {
		t.Fatalf("len = %d, want 10", len(got))
	}

	assertEqual(t, got[0], football.Stadium{
		StadiumID: 400098290,
		Name:      "Atlanta Stadium",
		CityID:    400256355,
	})
}
