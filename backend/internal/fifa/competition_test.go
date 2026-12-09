package fifa

import (
	"testing"

	"fifa-dataset/pkg/football"
)

func TestClient_GetCompetition(t *testing.T) {
	t.Parallel()

	c := newClientTestClient(t, "/competitions/17", "competition.json")

	got, err := c.GetCompetition(t.Context(), 17)
	if err != nil {
		t.Fatal(err)
	}

	assertEqual(t, got, football.Competition{
		CompetitionID: 17,
		Name:          "FIFA World Cup™",
		Gender:        football.Male,
	})
}
