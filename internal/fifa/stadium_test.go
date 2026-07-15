package fifa

import (
	"fifa-dataset/pkg/football"
	"testing"
)

func TestClient_GetStadiums(t *testing.T) {
	c := newTestClient(t, "/stadiums/season/285023", "stadiums.json")

	got, err := c.GetStadiums(285023)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 10 {
		t.Fatalf("len = %d, want 10", len(got))
	}

	assertEqual(t, got[0], football.Stadium{
		StadiumID:   400098290,
		Name:        "Atlanta Stadium",
		CityID:      400256355,
		CityName:    "Atlanta",
		CountryCode: "USA",
		Turf:        nil,
		Location:    nil,
	})

	if got[0].Turf != nil {
		t.Errorf("Turf = %v, want nil", *got[0].Turf)
	}

	if got[0].Location != nil {
		t.Errorf("Location = %v, want nil", got[0].Location)
	}
}
