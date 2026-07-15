package fifa

import (
	"fifa-dataset/pkg/football"
	"testing"
)

func TestClient_GetCity(t *testing.T) {
	c := newTestClient(t, "/cities/id/400256355", "city.json")

	got, err := c.GetCity(400256355)
	if err != nil {
		t.Fatal(err)
	}

	assertEqual(t, got, football.City{
		CityID:      400256355,
		Name:        "ATLANTA",
		Alias:       "Atlanta",
		CountryCode: "USA",
		State:       "",
		TimeZoneID:  "Eastern Standard Time",
		Location:    nil,
	})

	if got.Location != nil {
		t.Errorf("Location = %v, want nil", got.Location)
	}
}
