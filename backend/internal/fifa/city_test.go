package fifa

import (
	"testing"

	"fifa-dataset/pkg/football"
)

func TestClient_GetCity(t *testing.T) {
	t.Parallel()

	c := newClientTestClient(t, "/cities/id/400256355", "city.json")

	got, err := c.GetCity(t.Context(), 400256355)
	if err != nil {
		t.Fatal(err)
	}

	assertEqual(t, got, football.City{
		CityID:      400256355,
		Name:        "ATLANTA",
		CountryCode: "USA",
	})
}
