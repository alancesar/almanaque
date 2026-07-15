package fifa

import (
	"fifa-dataset/pkg/football"
	"testing"
)

func TestClient_GetConfederations(t *testing.T) {
	c := newTestClient(t, "/confederations", "confederations.json")

	got, err := c.GetConfederations()
	if err != nil {
		t.Fatal(err)
	}

	if len(got) == 0 {
		t.Fatalf("len = 0, want > 0")
	}

	assertEqual(t, got[0], football.Confederation{
		ConfederationCode:    "CAF",
		Name:                 "Confédération Africaine de Football",
		Acronym:              "CAF",
		CountryCode:          "EGY",
		NumberOfAssociations: 54,
		Order:                1,
	})
}
