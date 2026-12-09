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
		AgeType:       football.Main,
	})
}

func TestClient_GetCompetitions(t *testing.T) {
	t.Parallel()

	c := newClientTestClient(t, "/competitions/all?type=3&footballType=0&count=500", "competitions.json")

	got, err := c.GetCompetitions(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	assertEqual(t, got, []football.Competition{
		{
			CompetitionID: 17,
			Name:          "FIFA World Cup™",
			Gender:        football.Male,
			AgeType:       football.Main,
		},
		{
			CompetitionID: 103,
			Name:          "FIFA Women's World Cup™",
			Gender:        football.Female,
			AgeType:       football.Main,
		},
	})
}
