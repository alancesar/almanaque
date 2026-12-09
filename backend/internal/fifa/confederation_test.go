package fifa

import (
	"testing"

	"fifa-dataset/pkg/football"
)

func TestClient_GetConfederations(t *testing.T) {
	t.Parallel()

	c := newClientTestClient(t, "/confederations", "confederations.json")

	got, err := c.GetConfederations(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	if len(got) == 0 {
		t.Fatalf("len = 0, want > 0")
	}

	assertEqual(t, got[0], football.Confederation{
		ConfederationCode: "CAF",
		Name:              "Confédération Africaine de Football",
		Acronym:           "CAF",
		CountryCode:       "EGY",
	})
}
